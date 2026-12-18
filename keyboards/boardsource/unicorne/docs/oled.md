# OLED screens

The Unicorne has two OLED screens, one on each half. Each screen is 128 × 32
pixels and 1-bit. The screens are mounted in portrait, so you see them as
32 pixels wide and 128 pixels tall.

- The **left screen** (master half) shows the greatsword. It shows the active
  layer.
- The **right screen** shows the spaceship. Its speed follows your WPM. The
  code is in `unicorne.c`.

## The greatsword

The greatsword is 32 × 470 pixels, so only a part of it fits on the screen.
Each layer shows a different part, with an engraved plate for that layer. A
layer change pans the screen along the sword to the new part.

| Layer | Name | Offset | Part on the screen |
| --- | --- | --- | --- |
| 3 | FN | 0 | The tip, and plate 3 |
| 2 | NAV | 116 | The blade, and plate 2 |
| 1 | SYM | 228 | The blade near the guard, and plate 1 |
| 0 | BASE | 342 | The guard ("BASE"), the grip and the pommel ("0") |

The offset is the sword row at the top of the screen. A bump up pans toward the
tip, and a bump down pans toward the pommel. Every layer change pans,
`MO(1)` included.

### The change animation

| Time after the change | What happens |
| --- | --- |
| 0–650 ms | Pan with ease-in-out. |
| 0–650 ms | Motion blur. The rows 2 px behind, or 3 px and 6 px behind, are added when the pan is fast. |
| 650–820 ms | The sword shakes 1 px. |
| 650–900 ms | 10 sparks fly off the edges. Each layer has its own fixed spark pattern. |
| 700–1100 ms | A glint band sweeps across the blade. |

If the layer changes during a pan, the new pan starts from the current
position. So a quick double bump does not jump.

When the keyboard is idle, a glint sweeps across the blade every 6 s.

### Why the idle glint stops

Each changed frame calls `oled_on()` in the QMK driver, and that resets the
sleep timer of the screen (`OLED_TIMEOUT`, 60 s). If the glint ran for ever,
the left screen would never go off, and the static image would burn in. So the
glint runs only while `last_input_activity_elapsed()` is less than
`OLED_TIMEOUT`. After that, the frame does not change, and the screen goes off.

`oled_write_raw()` marks only the bytes that changed. So a frame with the same
bytes does not wake the screen.

## How the code works

| File | What it holds |
| --- | --- |
| `greatsword.c` | The renderer. `greatsword_render()` runs on the master half from `oled_task_kb()`. |
| `greatsword_bitmap.h` | The sword pixels and the layer offsets. **Generated:** do not edit it by hand. |
| `tooling/sword.go` | The drawing of the sword, and the code that writes `greatsword_bitmap.h`. |
| `tooling/testdata/greatsword.golden` | The expected sword bytes, as hex, one row on each line. |

QMK sets `OLED_UPDATE_INTERVAL` to 50 ms on a split keyboard, so the
animation runs at 20 frames each second.

### The bitmap format

The bitmap holds 470 rows of 4 bytes, 1880 bytes in all, in `PROGMEM`. One
row is one line of the portrait screen. Byte `p` of a row holds the pixels
`8p` to `8p + 7` from the left, and bit `k` is pixel `8p + k`.

This order matches the OLED buffer. Row `v` of the screen is column
`127 - v` of the buffer, and byte `p` of the row goes to page `p`. So each frame
is a byte copy, with no bit rotation.

## How to change the sword

1. Edit `swordImage()` in `tooling/sword.go`. To move a plate, change
   `SWORD_STOPS`. The stops go into the header too.
2. Run `go test ./... -run TestSwordBitmap -update` in `tooling/`. This writes
   the new golden file.
3. Run `go run .` in `tooling/`. This writes `greatsword_bitmap.h` and the
   keymap.
4. Run `go test ./...`, then compile and flash both halves.

The first golden file came from the design canvas "Unicorne OLED layer art"
(option G). The Go code matches it byte for byte.
