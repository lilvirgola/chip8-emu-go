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

func TestQuirksDisplayWaitAndDefaultCycles(t *testing.T) {
	if XOChip.DisplayWait {
		t.Fatal("XOChip.DisplayWait should be false")
	}
	if SuperchipModern.DisplayWait {
		t.Fatal("SuperchipModern.DisplayWait should be false")
	}
	if !CosmacVIP.DisplayWait || !SuperchipLegacy.DisplayWait {
		t.Fatal("CosmacVIP and SuperchipLegacy should keep DisplayWait=true")
	}
	if got := DefaultCyclesPerFrame(XOChip); got != 1000 {
		t.Fatalf("DefaultCyclesPerFrame(XOChip) = %d, want 1000", got)
	}
	if got := DefaultCyclesPerFrame(CosmacVIP); got != 12 {
		t.Fatalf("DefaultCyclesPerFrame(CosmacVIP) = %d, want 12", got)
	}

	// XO-CHIP allows multiple DXYN draws in the same frame without stalling
	xo := NewCPU(XOChip, nil, nil)
	xo.I = 0x300
	xo.Memory[0x300] = 0x80
	xo.LoadROM([]byte{0xD0, 0x01, 0xD1, 0x11})
	if err := xo.Cycle(); err != nil || xo.Stalled {
		t.Fatalf("first XO-CHIP draw failed/stalled: err=%v stalled=%v", err, xo.Stalled)
	}
	if err := xo.Cycle(); err != nil || xo.Stalled {
		t.Fatalf("second XO-CHIP draw in same frame should not stall: err=%v stalled=%v", err, xo.Stalled)
	}
	if xo.PC != 0x204 {
		t.Fatalf("got PC=%#x, want 0x204", xo.PC)
	}

	// CosmacVIP stalls on second DXYN until TickTimers
	vip := NewCPU(CosmacVIP, nil, nil)
	vip.I = 0x300
	vip.Memory[0x300] = 0x80
	vip.LoadROM([]byte{0xD0, 0x01, 0xD1, 0x11})
	if err := vip.Cycle(); err != nil || vip.Stalled {
		t.Fatalf("first VIP draw failed/stalled: err=%v stalled=%v", err, vip.Stalled)
	}
	if err := vip.Cycle(); err != nil {
		t.Fatal(err)
	}
	if !vip.Stalled || vip.PC != 0x202 {
		t.Fatalf("second VIP draw should stall at PC=0x202: stalled=%v PC=%#x", vip.Stalled, vip.PC)
	}
	vip.TickTimers()
	if err := vip.Cycle(); err != nil || vip.Stalled || vip.PC != 0x204 {
		t.Fatalf("after TickTimers VIP should execute draw: err=%v stalled=%v PC=%#x", err, vip.Stalled, vip.PC)
	}
}

func TestFastExecuteMatchesTable(t *testing.T) {
	samples := []uint16{
		0x00C3, 0x00D2, 0x00E0, 0x00FB, 0x00FC, 0x00FE, 0x00FF,
		0x1234, 0x2345, 0x3100, 0x4100, 0x5120, 0x5122, 0x5123, 0x5014,
		0x6142, 0x7101, 0x8120, 0x8121, 0x8122, 0x8123, 0x8124, 0x8125,
		0x8126, 0x8127, 0x812E, 0x9120, 0xA300, 0xB300, 0xC1FF, 0xD121,
		0xE19E, 0xE1A1, 0xF000, 0xF301, 0xF002, 0xF107, 0xF115, 0xF118,
		0xF11E, 0xF129, 0xF130, 0xF133, 0xF13A, 0xF155, 0xF165, 0xF175, 0xF185,
	}

	for _, op := range samples {
		if _, ok := lookupOpcode(op); !ok {
			t.Fatalf("sample %04X missing from opcodes table", op)
		}
		c1 := NewCPU(XOChip, nil, nil)
		c1.I = 0x300
		c1.PC = 0x202
		if err := c1.Execute(op); err != nil {
			t.Fatalf("Execute(%04X) unexpected error: %v", op, err)
		}
	}

	c := NewCPU(XOChip, nil, nil)
	if err := c.Execute(0xFFFF); err == nil {
		t.Fatal("expected error for unknown opcode 0xFFFF")
	}
	if err := c.Execute(0x5129); err == nil {
		t.Fatal("expected error for unknown opcode 0x5129")
	}
}

