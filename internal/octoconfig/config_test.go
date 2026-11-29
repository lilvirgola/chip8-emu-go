package octoconfig

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultAndToQuirks(t *testing.T) {
	cfg := Default()
	if cfg.TickRate != 2000 {
		t.Fatalf("unexpected default TickRate: %d", cfg.TickRate)
	}
	if cfg.Plane1 != (color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}) {
		t.Fatalf("unexpected default Plane1: %+v", cfg.Plane1)
	}

	q := cfg.ToQuirks()
	if !q.IncrementI || !q.VFReset || !q.Wrapping {
		t.Fatalf("expected inverted Octo defaults (IncrementI=true, VFReset=true, Wrapping=true), got %+v", q)
	}
	if q.ShiftSetVX || q.Jumping || q.DisplayWait {
		t.Fatalf("expected false for ShiftSetVX/Jumping/DisplayWait, got %+v", q)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.ini")
	content := `
# sample config
core.tickrate = 900
color.plane0 = #112233
color.plane1 = #445566
color.plane2 = #778899
color.plane3 = #AABBCC
quirks.shift = 1
quirks.loadstore = 1
quirks.jump0 = 1
quirks.logic = 1
quirks.clip = 1
quirks.vblank = 1
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TickRate != 900 {
		t.Fatalf("got TickRate=%d, want 900", cfg.TickRate)
	}
	if cfg.Plane0 != (color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF}) {
		t.Fatalf("unexpected Plane0: %+v", cfg.Plane0)
	}
	if cfg.Plane3 != (color.RGBA{R: 0xAA, G: 0xBB, B: 0xCC, A: 0xFF}) {
		t.Fatalf("unexpected Plane3: %+v", cfg.Plane3)
	}

	q := cfg.ToQuirks()
	if !q.ShiftSetVX || q.IncrementI || !q.Jumping || q.VFReset || q.Wrapping || !q.DisplayWait {
		t.Fatalf("unexpected quirks from config: %+v", q)
	}
}

func TestParseBytesSectionsAndBooleans(t *testing.T) {
	raw := []byte(`
[core]
; semicolon comment
core.tickrate = 2000
quirks.shift = true
quirks.vblank = FALSE
`)
	cfg, err := ParseBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TickRate != 2000 {
		t.Fatalf("got TickRate=%d, want 2000", cfg.TickRate)
	}
	if !cfg.QuirkShift || cfg.QuirkVBlank {
		t.Fatalf("unexpected bool quirk values: shift=%v vblank=%v", cfg.QuirkShift, cfg.QuirkVBlank)
	}
}

