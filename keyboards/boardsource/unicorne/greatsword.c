// SPDX-License-Identifier: GPL-2.0-or-later
#include "quantum.h"
#include "greatsword.h"
#include "greatsword_bitmap.h"

#ifdef OLED_ENABLE

#    define SCREEN_COLS 32
#    define SCREEN_ROWS 128
#    define SCREEN_PAGES (SCREEN_COLS / 8)

#    define PAN_MS 650
#    define BLUR_STEP_MS 50
#    define SHAKE_START_MS 650
#    define SHAKE_END_MS 820
#    define SHAKE_STEP_MS 50
#    define SPARK_START_MS 650
#    define SPARK_END_MS 900
#    define SPARK_COUNT 10
#    define GLINT_START_MS 700
#    define GLINT_MS 400
#    define ANIMATION_MS 1100
#    define IDLE_GLINT_PERIOD_MS 6000

static const uint16_t stops[] = GREATSWORD_STOPS;

static uint8_t  screen[SCREEN_PAGES * SCREEN_ROWS];
static uint8_t  shown_layer = UINT8_MAX;
static int16_t  pan_from;
static int16_t  pan_to;
static uint32_t changed_at;
static uint32_t spark_seed;

static uint16_t ease(uint32_t elapsed) {
    if (elapsed >= PAN_MS) {
        return 1024;
    }
    uint32_t progress = elapsed * 1024 / PAN_MS;
    if (progress < 512) {
        return 2 * progress * progress / 1024;
    }
    uint32_t rest = 2048 - 2 * progress;
    return 1024 - rest * rest / 2048;
}

static int16_t offset_at(uint32_t elapsed) {
    int32_t scaled = (int32_t)(pan_to - pan_from) * ease(elapsed);
    return pan_from + (int16_t)((scaled >= 0 ? scaled + 512 : scaled - 512) / 1024);
}

static int16_t round_to_int(float value) {
    int16_t whole = (int16_t)value;
    if ((float)whole > value) {
        whole--;
    }
    return (value - (float)whole) >= 0.5f ? whole + 1 : whole;
}

static void put(int16_t col, int16_t row, bool lit) {
    if (col < 0 || row < 0 || col >= SCREEN_COLS || row >= SCREEN_ROWS) {
        return;
    }
    uint16_t index = (col / 8) * SCREEN_ROWS + (SCREEN_ROWS - 1 - row);
    uint8_t  mask  = 1 << (col % 8);
    if (lit) {
        screen[index] |= mask;
    } else {
        screen[index] &= ~mask;
    }
}

static uint8_t sword_byte(int16_t row, uint8_t page) {
    if (row < 0 || row >= GREATSWORD_ROWS) {
        return 0;
    }
    return pgm_read_byte(&greatsword_bitmap[row * SCREEN_PAGES + page]);
}

static void draw_window(int16_t offset, int8_t shake, int8_t trail_sign, uint8_t blur) {
    static const int8_t trails[3][3] = {{0, 0, 0}, {0, 2, 2}, {0, 3, 6}};
    for (int16_t row = 0; row < SCREEN_ROWS; row++) {
        for (uint8_t page = 0; page < SCREEN_PAGES; page++) {
            uint8_t bits = 0;
            for (uint8_t i = 0; i < 3; i++) {
                bits |= sword_byte(offset + row + shake + trail_sign * trails[blur][i], page);
            }
            screen[page * SCREEN_ROWS + (SCREEN_ROWS - 1 - row)] = bits;
        }
    }
}

static void draw_glint(uint32_t elapsed) {
    int16_t band = -40 + (int16_t)(elapsed * 200 / GLINT_MS);
    for (int16_t row = 0; row < SCREEN_ROWS; row++) {
        for (int16_t col = 1; col < SCREEN_COLS - 1; col++) {
            int16_t depth = 2 * col + row - band;
            if (depth >= 0 && depth < 3) {
                put(col, row, (col + row) % 2 == 0 || depth == 1);
            }
        }
    }
}

static float spark_random(void) {
    spark_seed += 0x6D2B79F5;
    uint32_t t = spark_seed;
    t          = (t ^ t >> 15) * (1 | t);
    t          = (t + (t ^ t >> 7) * (61 | t)) ^ t;
    return (float)(t ^ t >> 14) / 4294967296.0f;
}

static void draw_sparks(uint32_t elapsed, uint8_t layer) {
    float progress = (float)(elapsed - SPARK_START_MS) / (SPARK_END_MS - SPARK_START_MS);
    spark_seed     = layer * 31 + 5;
    for (uint8_t i = 0; i < SPARK_COUNT; i++) {
        bool  right  = i % 2;
        float angle  = (spark_random() - 0.5f) * 1.6f;
        float speed  = 6 + spark_random() * 14;
        float angle2 = angle * angle;
        float cosine = 1 - angle2 / 2 + angle2 * angle2 / 24;
        float sine   = angle * (1 - angle2 / 6 + angle2 * angle2 / 120);
        float x      = progress * speed * cosine;
        float y      = 64 + (spark_random() - 0.5f) * 40 + progress * speed * sine * 2 + progress * progress * 10;
        if (right) {
            x = 31 - x;
        }
        put(round_to_int(x), round_to_int(y), true);
        put(round_to_int(x + (right ? 1 : -1)), round_to_int(y - 1), true);
    }
}

static bool keyboard_active(void) {
#    if OLED_TIMEOUT > 0
    return last_input_activity_elapsed() < OLED_TIMEOUT;
#    else
    return true;
#    endif
}

void greatsword_render(void) {
    uint8_t layer = get_highest_layer(layer_state);
    if (layer >= ARRAY_SIZE(stops)) {
        layer = ARRAY_SIZE(stops) - 1;
    }

    uint32_t now = timer_read32();
    if (shown_layer == UINT8_MAX) {
        shown_layer = layer;
        pan_from    = stops[layer];
        pan_to      = stops[layer];
        changed_at  = now - ANIMATION_MS;
    } else if (layer != shown_layer) {
        pan_from    = offset_at(timer_elapsed32(changed_at));
        pan_to      = stops[layer];
        changed_at  = now;
        shown_layer = layer;
    }

    uint32_t elapsed = timer_elapsed32(changed_at);
    bool     busy    = elapsed < ANIMATION_MS;
    int16_t  offset  = offset_at(elapsed);

    int8_t shake = 0;
    if (elapsed >= SHAKE_START_MS && elapsed < SHAKE_END_MS) {
        shake = (elapsed / SHAKE_STEP_MS) % 2 ? 1 : -1;
    }

    uint8_t blur = 0;
    if (elapsed < PAN_MS) {
        uint32_t before = elapsed > BLUR_STEP_MS ? elapsed - BLUR_STEP_MS : 0;
        int16_t  speed  = abs(offset - offset_at(before));
        blur            = speed > 14 ? 2 : speed > 6 ? 1 : 0;
    }

    draw_window(offset, shake, pan_to > pan_from ? -1 : 1, blur);

    if (busy) {
        if (elapsed >= GLINT_START_MS && elapsed < GLINT_START_MS + GLINT_MS) {
            draw_glint(elapsed - GLINT_START_MS);
        }
        if (elapsed >= SPARK_START_MS && elapsed < SPARK_END_MS) {
            draw_sparks(elapsed, layer);
        }
    } else if (keyboard_active()) {
        uint32_t cycle = now % IDLE_GLINT_PERIOD_MS;
        if (cycle >= IDLE_GLINT_PERIOD_MS - GLINT_MS) {
            draw_glint(cycle - (IDLE_GLINT_PERIOD_MS - GLINT_MS));
        }
    }

    oled_write_raw((const char *)screen, sizeof(screen));
}

#endif
