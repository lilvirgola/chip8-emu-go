package emulator

import (
	"bytes"
	myAudio "chip8/internal/audio"
	"chip8/internal/cpu"
	"chip8/internal/display"
	"chip8/internal/keyboard"
	"chip8/internal/octoconfig"
	"chip8/internal/rom"
	"fmt"
	"image"
	"io/fs"
	"log"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

var speedPresets = []int{1, 5, 10, 12, 20, 30, 60, 100, 200, 500, 1000, 2000, 5000, 10000, 20000}

type Game struct {
	CPU        *cpu.CPU
	EmuDisplay *display.Display
	beepPlayer *audio.Player
	beepStream *myAudio.Beep

	cyclesPerFrame int
	debugFace      text.Face
	lineHeight     float64
	showDebug      bool

	// rom & config loading
	isRomLoaded   bool
	currentROM    []byte
	romMu         sync.Mutex
	pendingROM    []byte
	pendingConfig *octoconfig.Config
	loadingROM    bool
	loadingConfig bool
	romLoadErr    error
	romErrMsg     string

	// UI elements
	debugToggleBtn  *Button
	loadROMBtn      *Button
	loadConfigBtn   *Button
	cpuTypeSelector *CPUTypeSelector
	speedDownBtn    *Button
	speedLabelBtn   *Button
	speedUpBtn      *Button
}

func NewGame(c *cpu.CPU, disp *display.Display, beepStream *myAudio.Beep, beepPlayer *audio.Player, cyclesPerFrame int, r *rom.ROM) *Game {
	if cyclesPerFrame <= 0 {
		cyclesPerFrame = 12 // Default value if not provided or invalid
	}
	if c == nil {
		c = cpu.NewCPU(cpu.XOChip, beepStream, disp.SetColor) // Default to XOChip if not provided
	}
	var romData []byte
	if r != nil {
		romData = r.Data
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	Face := &text.GoTextFace{
		Source: src,
		Size:   20, // pixel size
	}
	m := Face.Metrics()
	lineHeight := m.HAscent + m.HDescent + m.HLineGap
	g := &Game{
		CPU:            c,
		EmuDisplay:     disp,
		beepStream:     beepStream,
		beepPlayer:     beepPlayer,
		cyclesPerFrame: cyclesPerFrame,
		debugFace:      Face,
		lineHeight:     lineHeight,
		currentROM:     romData,
		isRomLoaded:    len(romData) > 0,
	}

	g.debugToggleBtn = &Button{
		Rect:  image.Rect(0, 0, 100, 32),
		Label: "Debug",
		OnClick: func() {
			g.showDebug = !g.showDebug
		},
	}

	g.loadROMBtn = &Button{
		Rect:  image.Rect(0, 0, 124, 32),
		Label: "Load ROM",
		OnClick: func() {
			g.OnLoadROMClick()
		},
	}

	g.loadConfigBtn = &Button{
		Rect:  image.Rect(0, 0, 124, 32),
		Label: "Octo Cfg",
		OnClick: func() {
			g.OnLoadConfigClick()
		},
	}

	quirks, names := cpu.GetAvailableQuirks()
	g.cpuTypeSelector = NewCPUTypeSelector(
		quirks,
		names,
		c.Quirks,
		func(t cpu.Quirks) {
			g.switchCPUType(t)
		},
	)

	g.speedDownBtn = &Button{
		Rect:  image.Rect(0, 0, 36, 32),
		Label: "-",
		OnClick: func() {
			g.stepSpeed(-1)
		},
	}

	g.speedLabelBtn = &Button{
		Rect:  image.Rect(0, 0, 136, 32),
		Label: fmt.Sprintf("%d cyc/f", g.cyclesPerFrame),
		OnClick: func() {
			g.cycleSpeed()
		},
	}

	g.speedUpBtn = &Button{
		Rect:  image.Rect(0, 0, 36, 32),
		Label: "+",
		OnClick: func() {
			g.stepSpeed(1)
		},
	}

	slog.Debug("Game initialized", "cyclesPerFrame", cyclesPerFrame, "quirks", c.Quirks, "romSize", len(romData), "currentROM", len(g.currentROM))
	return g
}

func (g *Game) stepSpeed(delta int) {
	if delta > 0 {
		for _, p := range speedPresets {
			if p > g.cyclesPerFrame {
				g.cyclesPerFrame = p
				return
			}
		}
		g.cyclesPerFrame = speedPresets[len(speedPresets)-1]
		return
	}
	if delta < 0 {
		for i := len(speedPresets) - 1; i >= 0; i-- {
			if speedPresets[i] < g.cyclesPerFrame {
				g.cyclesPerFrame = speedPresets[i]
				return
			}
		}
		g.cyclesPerFrame = speedPresets[0]
	}
}

func (g *Game) cycleSpeed() {
	for _, p := range speedPresets {
		if p > g.cyclesPerFrame {
			g.cyclesPerFrame = p
			return
		}
	}
	g.cyclesPerFrame = speedPresets[0]
}

func (g *Game) queueROM(data []byte, err error) {
	g.romMu.Lock()
	g.pendingROM = data
	g.romLoadErr = err
	g.romMu.Unlock()
}

func (g *Game) queueConfig(cfg *octoconfig.Config, err error) {
	g.romMu.Lock()
	g.pendingConfig = cfg
	g.romLoadErr = err
	g.romMu.Unlock()
}

func (g *Game) applyOctoConfig(cfg octoconfig.Config) {
	g.EmuDisplay.Colors = [4][3]byte{
		{cfg.Plane0.R, cfg.Plane0.G, cfg.Plane0.B},
		{cfg.Plane1.R, cfg.Plane1.G, cfg.Plane1.B},
		{cfg.Plane2.R, cfg.Plane2.G, cfg.Plane2.B},
		{cfg.Plane3.R, cfg.Plane3.G, cfg.Plane3.B},
	}
	if cfg.TickRate > 0 {
		g.cyclesPerFrame = cfg.TickRate
	}
	quirks := cfg.ToQuirks()
	g.cpuTypeSelector.SetQuirks(quirks)
	g.romErrMsg = ""
	g.rebuildCPU(quirks)
	slog.Debug("Octo config applied", "cyclesPerFrame", g.cyclesPerFrame, "quirks", quirks)
}

func (g *Game) Update() error {

	sw, sh := display.WindowSizeW, display.WindowSizeH
	g.layoutButtons(sw, sh)

	g.speedLabelBtn.Label = fmt.Sprintf("%d cyc/f", g.cyclesPerFrame)
	g.debugToggleBtn.Update()
	g.loadROMBtn.Update()
	g.loadConfigBtn.Update()
	g.cpuTypeSelector.Update()
	g.speedDownBtn.Update()
	g.speedLabelBtn.Update()
	g.speedUpBtn.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyF9) {
		g.showDebug = !g.showDebug
	}

	if files := ebiten.DroppedFiles(); files != nil {
		g.romMu.Lock()
		if !g.loadingROM {
			g.loadingROM = true
			go g.loadROMFromFS(files)
		}
		g.romMu.Unlock()
	}

	g.romMu.Lock()
	romData := g.pendingROM
	g.pendingROM = nil
	cfg := g.pendingConfig
	g.pendingConfig = nil
	err := g.romLoadErr
	g.romLoadErr = nil
	g.romMu.Unlock()

	if err != nil {
		slog.Error("ROM/config load error", "error", err)
		g.romErrMsg = err.Error()
	}

	if cfg != nil {
		g.applyOctoConfig(*cfg)
	}

	if romData != nil {
		g.loadROM(romData)
	}
	if g.isRomLoaded {
		if g.CPU.Debug.Step {
			if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
				if err := g.CPU.Cycle(); err != nil {
					return err
				}
				g.CPU.TickTimers()
			}
		} else {
			for i := 0; i < g.cyclesPerFrame; i++ {
				if err := g.CPU.Cycle(); err != nil {
					return err
				}
				if g.CPU.Stalled {
					break
				}
			}
			g.CPU.TickTimers()
		}

		if g.beepStream != nil {
			if g.CPU.SoundTimer > 0 {
				g.beepStream.Activate()
			} else {
				g.beepStream.Deactivate()
			}
		}

		if g.CPU.DrawFlag {
			g.EmuDisplay.UpdateFromMemory(g.CPU.Display[:], g.CPU.Display2[:], g.CPU.HighRes)
			g.CPU.DrawFlag = false
		}
	} else if g.beepStream != nil {
		g.beepStream.Deactivate()
	}
	keys := keyboard.PollKeys()
	g.CPU.SetKeys(keys)
	return nil
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return display.WindowSizeW, display.WindowSizeH
}

func (g *Game) Draw(screen *ebiten.Image) {
	emuW, emuH := g.EmuDisplay.Size()
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()

	g.layoutButtons(sw, sh)

	scale := float64(sw) / float64(emuW)
	if s2 := float64(sh) / float64(emuH); s2 < scale {
		scale = s2
	}
	offsetX := (float64(sw) - float64(emuW)*scale) / 2
	offsetY := (float64(sh) - float64(emuH)*scale) / 2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(offsetX, offsetY)
	op.Filter = ebiten.FilterNearest

	g.EmuDisplay.DrawScaled(screen, op)

	if !g.isRomLoaded {
		msg := `Please load a ROM (.ch8/.c8/.bin) or use the "Load ROM" button`

		drawCenteredTextBox(
			screen,
			msg,
			g.debugFace,
			g.lineHeight,
			float64(screen.Bounds().Dx()),
			float64(screen.Bounds().Dy()),
		)
	}

	if g.romErrMsg != "" {
		tw, _ := text.Measure(g.romErrMsg, g.debugFace, g.lineHeight)
		drawTextBox(screen, g.romErrMsg, g.debugFace, g.lineHeight, (float64(sw)-tw)/2, 16, false)
	}

	if g.showDebug {
		g.drawDebugOverlay(screen, sw, sh)
	}

	// ui elements part
	mx, my := ebiten.CursorPosition()
	g.debugToggleBtn.Draw(screen, g.debugFace, g.debugToggleBtn.Contains(mx, my))
	g.loadROMBtn.Draw(screen, g.debugFace, g.loadROMBtn.Contains(mx, my))
	g.loadConfigBtn.Draw(screen, g.debugFace, g.loadConfigBtn.Contains(mx, my))
	g.cpuTypeSelector.Draw(screen, g.debugFace, g.cpuTypeSelector.Contains(mx, my))
	g.speedDownBtn.Draw(screen, g.debugFace, g.speedDownBtn.Contains(mx, my))
	g.speedLabelBtn.Draw(screen, g.debugFace, g.speedLabelBtn.Contains(mx, my))
	g.speedUpBtn.Draw(screen, g.debugFace, g.speedUpBtn.Contains(mx, my))
}

func isROMExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ch8", ".c8", ".bin":
		return true
	default:
		return false
	}
}

func isConfigExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ini", ".rc", ".cfg", ".octo", ".txt":
		return true
	default:
		return false
	}
}

func (g *Game) loadROMFromFS(files fs.FS) {
	defer func() {
		g.romMu.Lock()
		g.loadingROM = false
		g.romMu.Unlock()
	}()

	var romPath string
	var configPath string
	var fallbackPath string

	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch {
		case isROMExtension(path) && romPath == "":
			romPath = path
		case isConfigExtension(path) && configPath == "":
			configPath = path
		case fallbackPath == "":
			fallbackPath = path
		}
		return nil
	})
	if err != nil {
		g.queueROM(nil, fmt.Errorf("failed to inspect dropped files: %w", err))
		return
	}

	if romPath == "" && configPath == "" {
		romPath = fallbackPath
	}
	if romPath == "" && configPath == "" {
		g.queueROM(nil, fmt.Errorf("no ROM or Octo config file found"))
		return
	}

	var parsedCfg *octoconfig.Config
	if configPath != "" {
		cfgData, err := fs.ReadFile(files, configPath)
		if err != nil {
			g.queueConfig(nil, fmt.Errorf("failed to read dropped Octo config: %w", err))
			return
		}
		cfg, err := octoconfig.ParseBytes(cfgData)
		if err != nil {
			g.queueConfig(nil, err)
			return
		}
		parsedCfg = &cfg
	}

	var romData []byte
	if romPath != "" {
		data, err := fs.ReadFile(files, romPath)
		if err != nil {
			g.queueROM(nil, fmt.Errorf("failed to read dropped ROM: %w", err))
			return
		}
		if len(data) == 0 {
			g.queueROM(nil, fmt.Errorf("dropped ROM file is empty"))
			return
		}
		if len(data) > maxROMSize {
			g.queueROM(nil, fmt.Errorf("dropped ROM too large (%d bytes, max %d)", len(data), maxROMSize))
			return
		}
		romData = data
	}

	g.romMu.Lock()
	if parsedCfg != nil {
		g.pendingConfig = parsedCfg
	}
	if romData != nil {
		g.pendingROM = romData
	}
	g.romLoadErr = nil
	g.romMu.Unlock()
}
