package main

import (
	"encoding/hex"
	"flag"
	"os"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the current sword bitmap to the golden file")

const GOLDEN_PATH = "testdata/greatsword.golden"

func TestSwordBitmapMatchesCanvasGolden(t *testing.T) {
	if *update {
		data := swordBitmap(swordImage())
		lines := make([]string, 0, len(data)/SWORD_PAGES)
		for i := 0; i < len(data); i += SWORD_PAGES {
			lines = append(lines, hex.EncodeToString(data[i:i+SWORD_PAGES]))
		}
		if err := os.WriteFile(GOLDEN_PATH, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	raw, err := os.ReadFile(GOLDEN_PATH)
	if err != nil {
		t.Fatal(err)
	}
	want, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(string(raw)), "\n", ""))
	if err != nil {
		t.Fatal(err)
	}

	got := swordBitmap(swordImage())
	if len(got) != len(want) {
		t.Fatalf("bitmap length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d page %d = %#02x, want %#02x", i/SWORD_PAGES, i%SWORD_PAGES, got[i], want[i])
		}
	}
}

func TestSwordStopsShowEachPlateOnScreen(t *testing.T) {
	for layer, stop := range SWORD_STOPS {
		if stop < 0 || stop+128 > SWORD_HEIGHT {
			t.Fatalf("layer %d stop %d leaves the sword", layer, stop)
		}
	}
}

func TestBitmapHeaderDeclaresRowsAndStops(t *testing.T) {
	header := string(bitmapHeader(swordBitmap(swordImage())))
	for _, want := range []string{"#define GREATSWORD_ROWS 470", "#define GREATSWORD_STOPS {342, 228, 116, 0}", "greatsword_bitmap[GREATSWORD_ROWS * 4]"} {
		if !strings.Contains(header, want) {
			t.Fatalf("header does not contain %q", want)
		}
	}
}
