package main

import (
	"os"
	"strings"
	"testing"
)

const PANELS_GOLDEN_PATH = "testdata/panels.golden"

func TestPanelLevelsMatchCanvasGolden(t *testing.T) {
	all := panelLevels()
	if *update {
		lines := []string{}
		for _, levels := range all {
			for y := 0; y < PANEL_HEIGHT; y++ {
				var row strings.Builder
				for x := 0; x < PANEL_WIDTH; x++ {
					row.WriteByte('0' + levels[y*PANEL_WIDTH+x])
				}
				lines = append(lines, row.String())
			}
		}
		if err := os.WriteFile(PANELS_GOLDEN_PATH, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	raw, err := os.ReadFile(PANELS_GOLDEN_PATH)
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != len(all)*PANEL_HEIGHT {
		t.Fatalf("golden rows = %d, want %d", len(rows), len(all)*PANEL_HEIGHT)
	}
	mismatches := 0
	for i, levels := range all {
		for y := 0; y < PANEL_HEIGHT; y++ {
			row := rows[i*PANEL_HEIGHT+y]
			for x := 0; x < PANEL_WIDTH; x++ {
				if got, want := levels[y*PANEL_WIDTH+x], row[x]-'0'; got != want {
					if mismatches < 10 {
						t.Errorf("panel %d pixel (%d, %d) = %d, want %d", i, x, y, got, want)
					}
					mismatches++
				}
			}
		}
	}
	if mismatches > 0 {
		t.Fatalf("%d pixels differ from the canvas", mismatches)
	}
}

func TestPanelPlanesRoundTripLevels(t *testing.T) {
	for i, levels := range panelLevels() {
		planes := panelPlanes(levels)
		for v := 0; v < PANEL_HEIGHT; v++ {
			for u := 0; u < PANEL_WIDTH; u++ {
				index := (u/8)*PANEL_HEIGHT + (PANEL_HEIGHT - 1 - v)
				var got uint8
				for b := 0; b < PANEL_PLANES; b++ {
					got |= (planes[b][index] >> (u % 8) & 1) << b
				}
				if want := levels[v*PANEL_WIDTH+u]; got != want {
					t.Fatalf("panel %d pixel (%d, %d) = %d from planes, want %d", i, u, v, got, want)
				}
			}
		}
	}
}
