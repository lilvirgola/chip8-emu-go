//go:build !(js && wasm)

package emulator

import (
	"chip8/internal/octoconfig"
	"errors"
	"fmt"
	"os"

	"github.com/sqweek/dialog"
)

func openROMDialog() (string, error) {
	return dialog.File().Filter("CHIP-8 ROM", "ch8", "c8", "bin").Load()
}

func openConfigDialog() (string, error) {
	return dialog.File().Filter("Octo Config", "ini", "rc", "cfg", "txt", "octo").Load()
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

func (g *Game) OnLoadConfigClick() {
	g.romMu.Lock()
	if g.loadingConfig {
		g.romMu.Unlock()
		return
	}
	g.loadingConfig = true
	g.romMu.Unlock()

	go func() {
		defer func() {
			g.romMu.Lock()
			g.loadingConfig = false
			g.romMu.Unlock()
		}()

		path, err := openConfigDialog()
		if err != nil {
			if errors.Is(err, dialog.ErrCancelled) {
				return
			}
			g.queueConfig(nil, fmt.Errorf("config dialog error: %w", err))
			return
		}
		if path == "" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			g.queueConfig(nil, fmt.Errorf("failed to read Octo config: %w", err))
			return
		}
		cfg, err := octoconfig.ParseBytes(data)
		if err != nil {
			g.queueConfig(nil, err)
			return
		}
		g.queueConfig(&cfg, nil)
	}()
}
