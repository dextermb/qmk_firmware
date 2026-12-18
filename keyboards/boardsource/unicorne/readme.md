# Unicorne

![image](https://i.imgur.com/akJJFUmh.jpeg)

* Keyboard Maintainer: [waffle87](https://github.com/waffle87)
* Hardware Supported: Unicorne PCBs w/ integrated RP2040 microcontroller
* Hardware Availability: [boardsource.xyz](https://boardsource.xyz)

Make example for this keyboard (after setting up your build environment):

    make boardsource/unicorne:default

Flashing example for this keyboard:

    make boardsource/unicorne:default:flash

See the [build environment setup](https://docs.qmk.fm/#/getting_started_build_tools) and the [make instructions](https://docs.qmk.fm/#/getting_started_make_guide) for more information. Brand new to QMK? Start with our [Complete Newbs Guide](https://docs.qmk.fm/#/newbs).

## Bootloader

Enter the bootloader in 3 ways:

* **Bootmagic reset**: Hold down the key at (0,0) in the matrix (the top left key) and plug in the keyboard
* **Physical reset button**: Briefly press the button on the back of the PCB
* **Keycode in layout**: Press the key mapped to `QK_BOOT` if it is available. In the `rev_1` keymap, it is the top-right key of layer 2.

## The `rev_1` keymap

The `rev_1` keymap is a personal layout for the 3x6+3 split. A Go program in `tooling/` makes the file `keymaps/rev_1/keymap.json`. It also makes `greatsword_bitmap.h` and `panels_bitmap.h`, the art for the two OLED screens.

Do not edit `keymap.json`, `greatsword_bitmap.h` or `panels_bitmap.h` directly, because the next run of the generator replaces them. To change the layout, do these steps:

1. Edit the layers in `tooling/main.go`. `FIRST_HALF` holds the left half and `SECOND_HALF` holds the right half.
2. Run the tests:

        cd tooling && go test ./...

3. Generate the keymap:

        go run .

4. Compile the firmware:

        qmk compile -kb boardsource/unicorne -km rev_1

Each index in `FIRST_HALF` and `SECOND_HALF` is one layer. The two arrays must have the same number of layers, or the generator stops with an error.

### Layers

An empty key is `KC_NO`.

Layer 0, the base layer:

```
TAB   Q     W     E     R     T     | Y     U     I     O     P     BSPC
LSFT  A     S     D     F     G     | H     J     K     L     ;     ESC
LGUI  Z     X     C     V     B     | N     M     ,     .     /     '
                  LCTL  SPC   MO(1) | TO(1) ENT   RALT
```

Layer 1, numbers and symbols:

```
`       1       2       3       4       5       | 6       7       8       9       0
        !       @       #       $       %       | ^       &       *       (       )
                                                | -       =       [       ]       \       ~
                        LOPT            TO(0)   | TO(2)   ENT     QK_LLCK
```

Layer 2, arrows, RGB, and maintenance:

```
                UP                              | RM_VALU RM_HUEU RM_SATU RM_NEXT RM_TOGG QK_BOOT
        LEFT    DOWN    RIGHT                   | RM_VALD RM_HUED RM_SATD RM_PREV CK_TOGG
                                                |                                         EE_CLR
                                        TO(1)   | TO(3)   ENT     QK_LLCK
```

Layer 3, function and media keys:

```
ESC     F1      F2      F3      F4      F5      |
LSFT            PREV    PLAY    NEXT            |
                                                |
                                SPC     TO(2)   |         ENT     QK_LLCK
```

### Thumb keys

The thumb keys have the same function on each layer where possible:

* **Inner keys**: These keys change the layer. The right inner key goes to the next layer. The left inner key goes to the previous layer. On layer 0, the left inner key is `MO(1)`, which gives layer 1 only while you hold it. Layer 3 is the last layer, so its right inner key is empty.
* **Right middle key**: This key is `KC_ENT` on all layers.
* **Right outer key**: On layers 1 to 3, this key is `QK_LLCK`, which locks the active layer. For example, hold `MO(1)` and push `QK_LLCK` to stay on layer 1 after you release `MO(1)`.

### OLED screens

The left screen shows a greatsword that is too long to fit. Each layer shows a different part of the sword, and a layer change pans along it. The right screen shows three manga panels in turn, with a threshold fade between them. For the details, and for how to change the art, see [docs/oled.md](docs/oled.md).

### Maintenance keys

The two maintenance keys are on layer 2, in the far-right column. They are not on the thumbs, so an accidental push is less likely. One empty key is between them.

* **`QK_BOOT`** (top right): This key starts the bootloader, so that you can flash new firmware.
* **`EE_CLR`** (bottom right): This key clears the EEPROM. It erases the stored settings, such as the RGB effect and the clicky state. It does not erase the keymap, because the keymap is in the firmware.
