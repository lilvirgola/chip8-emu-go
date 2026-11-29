//go:build !(js && wasm)

package emulator

import (
	"errors"
	"fmt"
	"os"

	"github.com/sqweek/dialog"
)

func openROMDialog() (string, error) {
	return dialog.File().Filter("CHIP-8 ROM", "ch8", "c8", "bin").Load()
}

func (g *Game) OnLoadROMClick() {
	g.romMu.Lock()
	if g.loadingROM {
		g.romMu.Unlock()
		return
	}
	g.loadingROM = true
	g.romMu.Unlock()

	go func() {
		defer func() {
			g.romMu.Lock()
			g.loadingROM = false
			g.romMu.Unlock()
		}()

		path, err := openROMDialog()
		if err != nil {
			if errors.Is(err, dialog.ErrCancelled) {
				return
			}
			g.queueROM(nil, fmt.Errorf("file dialog error: %w", err))
			return
		}
		if path == "" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			g.queueROM(nil, fmt.Errorf("failed to read ROM file: %w", err))
			return
		}
		g.queueROM(data, nil)
	}()
}
