# OLED screens

The Unicorne has two OLED screens, one on each half. Each screen is 128 × 32
pixels and 1-bit. The screens are mounted in portrait, so you see them as
32 pixels wide and 128 pixels tall.

- The **left screen** (master half) shows the greatsword. It shows the active
  layer.
- The **right screen** (secondary half) shows three manga panels in turn.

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

The keymap has three layers, 0 to 2. So the screen never shows the tip and
plate 3, although `SWORD_STOPS` still holds a stop for them.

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

## The manga panels

The right screen shows three original panels in a dark-fantasy manga style:

1. Eclipse over the horizon.
2. Rest at sunset.
3. Eclipse and the swarm.

Each panel shows for 25 s. Then a threshold fade of 1.4 s goes to the next
panel: 0.7 s out, then 0.7 s in.

A layer change also moves to the next panel. If a panel is on hold, the fade
starts at once, and the next panel then holds for the full 25 s. If a fade is
already in progress, the layer change does nothing more. `MO(1)` counts too, so
each hold and each release of `MO(1)` changes the panel.

The right half learns the layer from the left half through
`SPLIT_LAYER_STATE_ENABLE` in `config.h`.

### The threshold fade

Each pixel of a panel has a grey level from 0 (black) to 7 (lit). A level
shows as a hatch pattern of that density. The fade multiplies each level by a
strength from 0 to 1, then rounds it:

```
lit = hatch(round(level × strength), x, y)
```

So the shadow hatching goes first and the solid lines go last, like ink that
dries. The strength goes from 1 to 0 on the old panel, then from 0 to 1 on the
new panel.

### Why the cycle pauses when the keyboard is idle

The cycle uses a clock that moves only while the keyboard is active. A frame
that does not change does not wake the screen, so the right screen sleeps after
`OLED_TIMEOUT`, together with the left screen. When you type again, the cycle
continues from where it stopped.

The right half is the secondary half, so it does not see the keys of the left
half. `SPLIT_ACTIVITY_ENABLE` in `config.h` syncs the activity time between the
halves, so that `last_input_activity_elapsed()` is correct on the right half.
`SPLIT_OLED_ENABLE` turns the right screen on and off with the left screen. A
changed frame calls `oled_on()` locally, so without the pause the right screen
could wake while the left screen sleeps.

## How the code works

| File | What it holds |
| --- | --- |
| `greatsword.c` | The renderer. `greatsword_render()` runs on the master half from `oled_task_kb()`. |
| `greatsword_bitmap.h` | The sword pixels and the layer offsets. **Generated:** do not edit it by hand. |
| `tooling/sword.go` | The drawing of the sword, and the code that writes `greatsword_bitmap.h`. |
| `tooling/testdata/greatsword.golden` | The expected sword bytes, as hex, one row on each line. |
| `panels.c` | The renderer of the right screen. `panels_render()` runs on the secondary half from `oled_task_kb()`. |
| `panels_bitmap.h` | The levels of the three panels. **Generated:** do not edit it by hand. |
| `tooling/panels.go` | The drawing of the panels, and the code that writes `panels_bitmap.h`. |
| `tooling/testdata/panels.golden` | The expected levels, one digit for each pixel, 128 rows for each panel. |

QMK sets `OLED_UPDATE_INTERVAL` to 50 ms on a split keyboard, so the
animation runs at 20 frames each second.

### The bitmap format

The bitmap holds 470 rows of 4 bytes, 1880 bytes in all, in `PROGMEM`. One
row is one line of the portrait screen. Byte `p` of a row holds the pixels
`8p` to `8p + 7` from the left, and bit `k` is pixel `8p + k`.

This order matches the OLED buffer. Row `v` of the screen is column
`127 - v` of the buffer, and byte `p` of the row goes to page `p`. So each frame
is a byte copy, with no bit rotation.

### The panel format

Each panel is 3 bit planes of 512 bytes, in the order of the OLED buffer. Plane
`b` holds bit `b` of the level of each pixel. So one byte from each plane gives
the levels of 8 pixels. The three panels use 4608 bytes in all.

The stipple noise in the panels uses an integer hash, not `sin()`. The `sin()`
of JavaScript and the `sin()` of Go can differ in the last bit, and the noise
would magnify that difference. The hash gives the same pixels in the canvas, in
Go and in C.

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

## How to change the panels

1. Edit `panelHorizon()`, `panelSunset()` or `panelSwarm()` in
   `tooling/panels.go`. To add a panel, add its function to `PANEL_MAKERS`.
2. Run `go test ./... -run TestPanelLevels -update` in `tooling/`. This writes
   the new golden file.
3. Run `go run .` in `tooling/`, then `go test ./...`.
4. To change the hold or the fade time, change `HOLD_MS` or `FADE_MS` in
   `panels.c`.
5. Compile and flash both halves.

The first golden file came from the "Manga panels for the right screen" board
on the design canvas. The Go code matches it level for level.
