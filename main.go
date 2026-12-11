package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/user/padbridge/internal/gamepad"
	"github.com/user/padbridge/internal/injector"
	"github.com/user/padbridge/internal/pe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed assets/*
var assetsFS embed.FS

//go:embed frontend/*
var frontendFS embed.FS

type App struct {
	ctx           context.Context
	gamepadReader *gamepad.ReaderManager
}

type GamepadInfo struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	VendorID  uint16 `json:"vendorId"`
	ProductID uint16 `json:"productId"`
	Version   uint16 `json:"version"`
	BusType   uint16 `json:"busType"`
	SDLGUID   string `json:"sdlGuid"`
	IsXInput  bool   `json:"isXInput"`
	Axes      int    `json:"axes"`
	Buttons   int    `json:"buttons"`
}

type GamepadEvent struct {
	Path   string `json:"path"`
	Type   uint8  `json:"type"`
	Number uint8  `json:"number"`
	Value  int16  `json:"value"`
	Time   uint32 `json:"time"`
}

type GameInspection struct {
	Path           string   `json:"path"`
	IsWindowsPE    bool     `json:"isWindowsPE"`
	Arch           string   `json:"arch"`
	ImportedDLLs   []string `json:"importedDlls"`
	TargetDLLs     []string `json:"targetDlls"`
	AntiCheatAlert string   `json:"antiCheatAlert"`
	GameDir        string   `json:"gameDir"`
	HasManifest    bool     `json:"hasManifest"`
}

type InjectResult struct {
	Success      bool     `json:"success"`
	Message      string   `json:"message"`
	FilesCreated []string `json:"filesCreated"`
	SDLConfig    string   `json:"sdlConfig"`
}

type Profile struct {
	Name   string            `json:"name"`
	Mapping map[string]string `json:"mapping"`
}

func NewApp() *App {
	return &App{
		gamepadReader: gamepad.NewReaderManager(),
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetGamepads() ([]GamepadInfo, error) {
	pads, err := gamepad.ListGamepads()
	if err != nil {
		return nil, err
	}
	result := make([]GamepadInfo, len(pads))
	for i, p := range pads {
		result[i] = GamepadInfo{
			Path:      p.Path,
			Name:      p.Name,
			VendorID:  p.VendorID,
			ProductID: p.ProductID,
			Version:   p.Version,
			BusType:   p.BusType,
			SDLGUID:   p.SDLGUID,
			IsXInput:  p.IsXInput,
			Axes:      p.Axes,
			Buttons:   p.Buttons,
		}
	}
	return result, nil
}

func (a *App) StartGamepadMonitor(path string) error {
	return a.gamepadReader.Start(a.ctx, path, func(ev gamepad.Event) {
		wailsRuntime.EventsEmit(a.ctx, "gamepad-event", GamepadEvent{
			Path:   ev.Path,
			Type:   ev.Type,
			Number: ev.Number,
			Value:  ev.Value,
			Time:   ev.Time,
		})
	})
}

func (a *App) StopGamepadMonitor(path string) error {
	return a.gamepadReader.Stop(path)
}

func (a *App) InspectGame(filePath string) (*GameInspection, error) {
	insp, err := pe.InspectGame(filePath)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.Join(insp.GameDir, ".padbridge.json")
	_, hasManifest := os.Stat(manifestPath)
	return &GameInspection{
		Path:           insp.Path,
		IsWindowsPE:    insp.IsWindowsPE,
		Arch:           insp.Arch,
		ImportedDLLs:   insp.ImportedDLLs,
		TargetDLLs:     insp.TargetDLLs,
		AntiCheatAlert: insp.AntiCheatAlert,
		GameDir:        insp.GameDir,
		HasManifest:    hasManifest == nil,
	}, nil
}

func (a *App) InjectConfig(gamePath string, gamepadPath string, profileName string) (*InjectResult, error) {
	insp, err := pe.InspectGame(gamePath)
	if err != nil {
		return nil, err
	}
	pads, err := gamepad.ListGamepads()
	if err != nil {
		return nil, err
	}
	var selectedPad *gamepad.Info
	for _, p := range pads {
		if p.Path == gamepadPath {
			selectedPad = &p
			break
		}
	}
	if selectedPad == nil {
		return nil, fmt.Errorf("gamepad not found: %s", gamepadPath)
	}

	profiles, err := a.getProfiles()
	if err != nil {
		return nil, err
	}
	var profileMap map[string]string
	if profileName != "" {
		for _, prof := range profiles {
			if prof.Name == profileName {
				profileMap = prof.Mapping
				break
			}
		}
	}

	result, err := injector.Inject(insp, selectedPad, profileMap, assetsFS)
	if err != nil {
		return nil, err
	}
	return &InjectResult{
		Success:      result.Success,
		Message:      result.Message,
		FilesCreated: result.FilesCreated,
		SDLConfig:    result.SDLConfig,
	}, nil
}

func (a *App) RevertConfig(gameDir string) error {
	return injector.Revert(gameDir)
}

func (a *App) GetSDLConfigString(gamePath string, gamepadPath string) (string, error) {
	insp, err := pe.InspectGame(gamePath)
	if err != nil {
		return "", err
	}
	pads, err := gamepad.ListGamepads()
	if err != nil {
		return "", err
	}
	var selectedPad *gamepad.Info
	for _, p := range pads {
		if p.Path == gamepadPath {
			selectedPad = &p
			break
		}
	}
	if selectedPad == nil {
		return "", fmt.Errorf("gamepad not found: %s", gamepadPath)
	}
	return injector.GenerateSDLConfig(insp, selectedPad), nil
}

func (a *App) GetProfiles() ([]Profile, error) {
	profiles, err := a.getProfiles()
	if err != nil {
		return nil, err
	}
	result := make([]Profile, len(profiles))
	for i, p := range profiles {
		result[i] = Profile{Name: p.Name, Mapping: p.Mapping}
	}
	return result, nil
}

func (a *App) getProfiles() ([]injector.Profile, error) {
	data, err := assetsFS.ReadFile("assets/profiles.json")
	if err != nil {
		return nil, err
	}
	var profiles []injector.Profile
	if err := json.Unmarshal(data, &profiles); err != nil {
		return nil, err
	}
	return profiles, nil
}

func (a *App) SelectGameFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Game Executable",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Windows Executables (*.exe)", Pattern: "*.exe"},
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
}

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:  "PadBridge",
		Width:  960,
		Height: 640,
		AssetServer: &assetserver.Options{
			Assets: frontendFS,
		},
		OnStartup: app.Startup,
		Bind: []interface{}{
			app,
		},
		DisableResize: false,
		Fullscreen:    false,
		Frameless:     false,
		MinWidth:      480,
		MinHeight:     560,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}