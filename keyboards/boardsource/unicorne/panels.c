// SPDX-License-Identifier: GPL-2.0-or-later
#include "quantum.h"
#include "panels.h"
#include "panels_bitmap.h"

#ifdef OLED_ENABLE

#    define SCREEN_COLS 32
#    define SCREEN_ROWS 128
#    define SCREEN_PAGES (SCREEN_COLS / 8)

#    define HOLD_MS 25000
#    define FADE_MS 1400
#    define HALF_FADE_MS (FADE_MS / 2)
#    define PERIOD_MS (HOLD_MS + FADE_MS)
#    define FULL_STRENGTH 256

static uint8_t  screen[SCREEN_PAGES * SCREEN_ROWS];
static uint32_t active_ms;
static uint32_t last_call;
static bool     started;
static uint8_t  shown_layer;

static bool hatch(uint8_t level, int16_t col, int16_t row) {
    int16_t a = (col + row) % 64;
    int16_t b = ((col - row) % 64 + 64) % 64;
    switch (level) {
        case 0:
            return false;
        case 1:
            return a % 5 == 0 && row % 2 == 0;
        case 2:
            return a % 4 == 0;
        case 3:
            return a % 3 == 0;
        case 4:
            return a % 3 == 0 || b % 4 == 0;
        case 5:
            return a % 2 == 0 || b % 3 == 0;
        case 6:
            return !(a % 3 == 1 && b % 3 == 1);
        default:
            return true;
    }
}

static void draw_panel(uint8_t panel, uint16_t strength) {
    for (uint8_t page = 0; page < SCREEN_PAGES; page++) {
        for (uint8_t x = 0; x < SCREEN_ROWS; x++) {
            uint16_t index = page * SCREEN_ROWS + x;
            uint8_t  plane0 = pgm_read_byte(&panel_planes[panel][0][index]);
            uint8_t  plane1 = pgm_read_byte(&panel_planes[panel][1][index]);
            uint8_t  plane2 = pgm_read_byte(&panel_planes[panel][2][index]);
            uint8_t  bits   = 0;
            for (uint8_t bit = 0; bit < 8; bit++) {
                uint8_t level  = (plane0 >> bit & 1) | (plane1 >> bit & 1) << 1 | (plane2 >> bit & 1) << 2;
                uint8_t scaled = (level * strength + FULL_STRENGTH / 2) / FULL_STRENGTH;
                if (hatch(scaled, page * 8 + bit, SCREEN_ROWS - 1 - x)) {
                    bits |= 1 << bit;
                }
            }
            screen[index] = bits;
        }
    }
}

static bool keyboard_active(void) {
#    if OLED_TIMEOUT > 0
    return last_input_activity_elapsed() < OLED_TIMEOUT;
#    else
    return true;
#    endif
}

void panels_render(void) {
    uint32_t now = timer_read32();
    uint8_t  layer = get_highest_layer(layer_state);
    if (!started) {
        started     = true;
        last_call   = now;
        shown_layer = layer;
    }
    uint32_t step = timer_elapsed32(last_call);
    last_call     = now;
    if (keyboard_active()) {
        active_ms += step;
    }

    if (layer != shown_layer) {
        shown_layer       = layer;
        uint32_t in_cycle = active_ms % PERIOD_MS;
        if (in_cycle < HOLD_MS) {
            active_ms += HOLD_MS - in_cycle;
        }
    }

    uint32_t slot     = active_ms / PERIOD_MS;
    uint32_t elapsed  = active_ms % PERIOD_MS;
    uint8_t  panel    = slot % PANEL_COUNT;
    uint16_t strength = FULL_STRENGTH;
    if (elapsed >= HOLD_MS) {
        uint32_t fade = elapsed - HOLD_MS;
        if (fade < HALF_FADE_MS) {
            strength = FULL_STRENGTH - fade * FULL_STRENGTH / HALF_FADE_MS;
        } else {
            panel    = (slot + 1) % PANEL_COUNT;
            strength = (fade - HALF_FADE_MS) * FULL_STRENGTH / HALF_FADE_MS;
        }
    }

    draw_panel(panel, strength);
    oled_write_raw((const char *)screen, sizeof(screen));
}

#endif
