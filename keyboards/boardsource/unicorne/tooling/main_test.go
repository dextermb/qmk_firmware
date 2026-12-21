package main

import (
	"reflect"
	"testing"
)

func TestBuildLayerPreservesSplit3x6x3Order(t *testing.T) {
	want := []string{
		"KC_TAB", "KC_Q", "KC_W", "KC_E", "KC_R", "KC_T",
		"KC_Y", "KC_U", "KC_I", "KC_O", "KC_P", "KC_BSPC",
		"KC_LSFT", "KC_A", "KC_S", "KC_D", "KC_F", "KC_G",
		"KC_H", "KC_J", "KC_K", "KC_L", "KC_SCLN", "KC_ESC",
		"KC_LGUI", "KC_Z", "KC_X", "KC_C", "KC_V", "KC_B",
		"KC_N", "KC_M", "KC_COMM", "KC_DOT", "KC_SLSH", "KC_QUOT",
		"KC_LCTL", "KC_SPC", "MO(1)",
		"TO(1)", "KC_ENT", "KC_RALT",
	}

	got := buildLayer(FIRST_HALF[0], SECOND_HALF[0])
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildLayer() mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildLayersRejectsMismatchedHalves(t *testing.T) {
	_, err := buildLayers(FIRST_HALF[:1], SECOND_HALF[:2])
	if err == nil {
		t.Fatal("buildLayers() expected mismatch error")
	}
}

func TestBuildKeymapBuildsThreeLayers(t *testing.T) {
	keymap, err := buildKeymap()
	if err != nil {
		t.Fatalf("buildKeymap() error = %v", err)
	}

	if got, want := len(keymap.Layers), 3; got != want {
		t.Fatalf("layer count = %d, want %d", got, want)
	}

	for idx, layer := range keymap.Layers {
		if got, want := len(layer), 42; got != want {
			t.Fatalf("layer %d key count = %d, want %d", idx, got, want)
		}
	}
}

func TestBuildKeymapMergesNavigationAndFunctionLayer(t *testing.T) {
	want := []string{
		"KC_ESCAPE", "KC_F1", "KC_F2", "KC_F3", "KC_F4", "KC_F5",
		"KC_F6", "KC_F7", "KC_F8", "KC_F9", "KC_F10", "KC_BSPC",
		"KC_LSFT", "KC_MEDIA_PREV_TRACK", "KC_UP", "KC_MEDIA_NEXT_TRACK", "KC_MEDIA_PLAY_PAUSE", "KC_NO",
		"RM_VALU", "RM_HUEU", "RM_SATU", "RM_NEXT", "RM_TOGG", "QK_BOOT",
		"KC_NO", "KC_LEFT", "KC_DOWN", "KC_RGHT", "KC_NO", "KC_NO",
		"RM_VALD", "RM_HUED", "RM_SATD", "RM_PREV", "ANY(CK_TOGG)", "EE_CLR",
		"KC_NO", "KC_SPC", "TO(1)",
		"KC_NO", "KC_ENT", "QK_LLCK",
	}

	keymap, err := buildKeymap()
	if err != nil {
		t.Fatalf("buildKeymap() error = %v", err)
	}

	if got := keymap.Layers[2]; !reflect.DeepEqual(got, want) {
		t.Fatalf("layer 2 mismatch\n got: %#v\nwant: %#v", got, want)
	}
}
