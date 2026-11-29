package emulator

import (
	"chip8/internal/cpu"
	"fmt"
	"log/slog"
)

const maxROMSize = 65536 - 0x200

func (g *Game) loadROM(data []byte) {
	if len(data) == 0 {
		g.romErrMsg = "ROM file is empty"
		slog.Error("ROM load failed", "error", g.romErrMsg)
		return
	}
	if len(data) > maxROMSize {
		g.romErrMsg = fmt.Sprintf("ROM too large (%d bytes, max %d)", len(data), maxROMSize)
		slog.Error("ROM load failed", "error", g.romErrMsg)
		return
	}

	if g.beepStream != nil {
		g.beepStream.Reset()
	}
	g.EmuDisplay.Reset()

	// new cpu instance to reset the state with the last quirks and display callback
	newCPU := cpu.NewCPU(g.CPU.Quirks, g.beepStream, g.EmuDisplay.SetColor)
	newCPU.Debug.Enabled = g.CPU.Debug.Enabled
	newCPU.Debug.Step = g.CPU.Debug.Step
	newCPU.LoadROM(data)

	g.CPU = newCPU
	g.currentROM = data
	g.isRomLoaded = true
	g.romErrMsg = ""
	g.CPU.DrawFlag = false
	g.showDebug = false
	slog.Debug("ROM loaded", "size", len(data))
}
