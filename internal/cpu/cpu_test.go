package cpu

import (
	myAudio "chip8/internal/audio"
	"testing"
)

func TestFontAddresses(t *testing.T) {
	c := NewCPU(CosmacVIP, nil, nil)

	c.V[0] = 0x0
	if err := opFX29(c, 0xF029); err != nil {
		t.Fatal(err)
	}
	if c.I != 0x50 {
		t.Fatalf("FX29 digit 0: got I=%#x, want 0x50", c.I)
	}

	c.V[1] = 0x2F // masked to 0xF
	if err := opFX29(c, 0xF129); err != nil {
		t.Fatal(err)
	}
	if c.I != 0x50+15*5 {
		t.Fatalf("FX29 digit 0x2F: got I=%#x, want %#x", c.I, 0x50+15*5)
	}

	c.V[2] = 0x3A // masked to 0xA
	if err := opFX30(c, 0xF230); err != nil {
		t.Fatal(err)
	}
	if c.I != 0xA0+10*10 {
		t.Fatalf("FX30 digit 0x3A: got I=%#x, want %#x", c.I, 0xA0+10*10)
	}
}

func TestVFOverwriteOrder(t *testing.T) {
	t.Run("8XY4_x_is_VF", func(t *testing.T) {
		c := NewCPU(CosmacVIP, nil, nil)
		c.V[0xF] = 0xFF
		c.V[0x1] = 0x01
		if err := op8XY4(c, 0x8F14); err != nil {
			t.Fatal(err)
		}
		if c.V[0xF] != 1 {
			t.Fatalf("got VF=%d, want carry=1", c.V[0xF])
		}
	})

	t.Run("8XY5_y_is_VF", func(t *testing.T) {
		c := NewCPU(CosmacVIP, nil, nil)
		c.V[0x2] = 10
		c.V[0xF] = 3
		if err := op8XY5(c, 0x82F5); err != nil {
			t.Fatal(err)
		}
		if c.V[0x2] != 7 || c.V[0xF] != 1 {
			t.Fatalf("got V2=%d VF=%d, want V2=7 VF=1", c.V[0x2], c.V[0xF])
		}
	})

	t.Run("8XY7_y_is_VF", func(t *testing.T) {
		c := NewCPU(CosmacVIP, nil, nil)
		c.V[0x2] = 3
		c.V[0xF] = 10
		if err := op8XY7(c, 0x82F7); err != nil {
			t.Fatal(err)
		}
		if c.V[0x2] != 7 || c.V[0xF] != 1 {
			t.Fatalf("got V2=%d VF=%d, want V2=7 VF=1", c.V[0x2], c.V[0xF])
		}
	})

	t.Run("8XY6_ShiftSetVX_x_is_VF", func(t *testing.T) {
		c := NewCPU(Chip48, nil, nil)
		c.V[0xF] = 0x05
		if err := op8XY6(c, 0x8F06); err != nil {
			t.Fatal(err)
		}
		if c.V[0xF] != 1 {
			t.Fatalf("got VF=%d, want 1", c.V[0xF])
		}
	})

	t.Run("8XYE_ShiftSetVX_x_is_VF", func(t *testing.T) {
		c := NewCPU(Chip48, nil, nil)
		c.V[0xF] = 0x81
		if err := op8XYE(c, 0x8F0E); err != nil {
			t.Fatal(err)
		}
		if c.V[0xF] != 1 {
			t.Fatalf("got VF=%d, want 1", c.V[0xF])
		}
	})
}

func TestSkipsOverF000NNNN(t *testing.T) {
	c := NewCPU(XOChip, nil, nil)
	c.PC = 0x200
	// 3000 (skip if V0 == 0), followed by F000 1234, followed by 6142 (V1 = 0x42)
	rom := []byte{
		0x30, 0x00,
		0xF0, 0x00,
		0x12, 0x34,
		0x61, 0x42,
	}
	c.LoadROM(rom)

	if err := c.Cycle(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x206 {
		t.Fatalf("got PC=%#x after skipping F000 NNNN, want 0x206", c.PC)
	}
	if err := c.Cycle(); err != nil {
		t.Fatal(err)
	}
	if c.V[1] != 0x42 {
		t.Fatalf("got V1=%#x, want 0x42", c.V[1])
	}
}

func TestKeyMaskingAndFX0ARelease(t *testing.T) {
	c := NewCPU(CosmacVIP, nil, nil)
	c.V[0] = 0x35 // masked to 5
	c.Keys[5] = true
	c.PC = 0x202
	if err := opEX9E(c, 0xE09E); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x204 {
		t.Fatalf("EX9E masked key: got PC=%#x, want 0x204", c.PC)
	}

	c.Keys[5] = false
	c.PC = 0x202
	if err := opEXA1(c, 0xE0A1); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x204 {
		t.Fatalf("EXA1 masked key: got PC=%#x, want 0x204", c.PC)
	}

	// FX0A waits for press AND release
	c.LoadROM([]byte{0xF1, 0x0A})
	c.Keys[7] = true
	if err := c.Cycle(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x200 {
		t.Fatalf("FX0A should stall while key is held (initial press): PC=%#x", c.PC)
	}
	if err := c.Cycle(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x200 {
		t.Fatalf("FX0A should stall until key release: PC=%#x", c.PC)
	}
	c.Keys[7] = false
	if err := c.Cycle(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x202 || c.V[1] != 7 {
		t.Fatalf("FX0A after release: got PC=%#x V1=%d, want 0x202 and 7", c.PC, c.V[1])
	}
}

func TestFX02WrapAnd5XY4Bounds(t *testing.T) {
	beep := myAudio.NewBeep()
	var gotIdx byte
	var gotRGB [3]byte
	calls := 0

	c := NewCPU(XOChip, beep, func(idx byte, rgb [3]byte) {
		gotIdx = idx
		gotRGB = rgb
		calls++
	})

	c.I = 0xFFF8
	for i := uint16(0); i < 16; i++ {
		c.Memory[c.I+i] = byte(i + 1)
	}
	if err := opFX02(c, 0xF002); err != nil {
		t.Fatal(err)
	}
	if c.AudioPattern[0] != 1 || c.AudioPattern[15] != 16 {
		t.Fatalf("FX02 wrap copy failed: %v", c.AudioPattern)
	}

	c.I = 0x300
	c.Memory[0x300] = 0xE0 // max red
	if err := op5XY4(c, 0x50F4); err != nil {
		t.Fatal(err)
	}
	if calls != 4 || gotIdx != 3 {
		t.Fatalf("5XY4 bounds failed: calls=%d lastIdx=%d rgb=%v", calls, gotIdx, gotRGB)
	}
}

func TestMultiPlaneDXYNAndWrappedScroll(t *testing.T) {
	c := NewCPU(XOChip, nil, nil)
	c.SelectedPlanes = 3
	c.I = 0x300
	c.Memory[0x300] = 0x80 // plane 0 top-left pixel
	c.Memory[0x301] = 0x40 // plane 1 pixel at x=1

	if err := opDXYN(c, 0xD001); err != nil {
		t.Fatal(err)
	}
	if !c.Display[0] || c.Display[1] {
		t.Fatalf("plane 0 pixels wrong: [0]=%v [1]=%v", c.Display[0], c.Display[1])
	}
	if c.Display2[0] || !c.Display2[1] {
		t.Fatalf("plane 1 pixels wrong: [0]=%v [1]=%v", c.Display2[0], c.Display2[1])
	}

	// Wrapped scroll right by 4 across both planes
	c.HighRes = false // 64x32
	c.scrollRight()
	if !c.Display[4] || !c.Display2[5] {
		t.Fatalf("multi-plane scroll right failed: p0[4]=%v p1[5]=%v", c.Display[4], c.Display2[5])
	}
}

