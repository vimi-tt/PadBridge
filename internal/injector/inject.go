package injector

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/user/padbridge/internal/gamepad"
	"github.com/user/padbridge/internal/pe"
)

// Profile represents a button/axis mapping profile
type Profile struct {
	Name    string            `json:"name"`
	Mapping map[string]string `json:"mapping"`
}

// InjectResult holds the result of injection
type InjectResult struct {
	Success      bool
	Message      string
	FilesCreated []string
	SDLConfig    string
}

// Manifest tracks files created by PadBridge for clean revert
type Manifest struct {
	Version     string   `json:"version"`
	Timestamp   string   `json:"timestamp"`
	GameDir     string   `json:"gameDir"`
	GameArch    string   `json:"gameArch"`
	GamepadGUID string   `json:"gamepadGuid"`
	Files       []string `json:"files"`
}

// Inject performs the injection based on game type and gamepad
func Inject(insp *pe.InspectionResult, gp *gamepad.Info, profileMap map[string]string, assetsFS embed.FS) (*InjectResult, error) {
	if insp.IsWindowsPE {
		return injectWindows(insp, gp, profileMap, assetsFS)
	}
	return injectLinux(insp, gp)
}

// injectWindows handles Wine/Proton games (Windows PE)
func injectWindows(insp *pe.InspectionResult, gp *gamepad.Info, profileMap map[string]string, assetsFS embed.FS) (*InjectResult, error) {
	var created []string
	gameDir := insp.GameDir

	// 1. Determine architecture and copy DLL
	dllAssetPath := "assets/x64/xinput1_3.dll"
	if insp.Arch == "x86" {
		dllAssetPath = "assets/x86/xinput1_3.dll"
	}

	dllData, err := assetsFS.ReadFile(dllAssetPath)
	if err != nil {
		return nil, fmt.Errorf("read embedded DLL: %w", err)
	}

	// Check if placeholder (empty or too small)
	if len(dllData) < 1000 {
		return nil, fmt.Errorf("DLL placeholder detected at %s - please replace with real x360ce DLL", dllAssetPath)
	}

	// Copy DLL for each target name
	for _, dllName := range insp.TargetDLLs {
		dst := filepath.Join(gameDir, dllName)
		if err := os.WriteFile(dst, dllData, 0644); err != nil {
			return nil, fmt.Errorf("write %s: %w", dllName, err)
		}
		created = append(created, dllName)
	}

	// 2. Generate x360ce.ini
	iniPath := filepath.Join(gameDir, "x360ce.ini")
	iniContent := generateX360CEIni(gp, profileMap)
	if err := os.WriteFile(iniPath, []byte(iniContent), 0644); err != nil {
		return nil, fmt.Errorf("write x360ce.ini: %w", err)
	}
	created = append(created, "x360ce.ini")

	// 3. Generate play_padbridge.sh wrapper script
	scriptPath := filepath.Join(gameDir, "play_padbridge.sh")
	scriptContent := generatePlayScript(insp, gp, profileMap)
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		return nil, fmt.Errorf("write play_padbridge.sh: %w", err)
	}
	created = append(created, "play_padbridge.sh")

	// 4. Generate SDL_GAMECONTROLLERCONFIG string
	sdlConfig := GenerateSDLConfig(insp, gp)

	// 5. Write manifest
	manifest := Manifest{
		Version:     "1.0",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		GameDir:     gameDir,
		GameArch:    insp.Arch,
		GamepadGUID: gp.SDLGUID,
		Files:       created,
	}
	manifestPath := filepath.Join(gameDir, ".padbridge.json")
	manifestData, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(manifestPath, manifestData, 0644); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}
	// Don't add manifest to created list - it's for tracking only

	return &InjectResult{
		Success:      true,
		Message:      fmt.Sprintf("Injected %d files for %s (%s)", len(created), gp.Name, insp.Arch),
		FilesCreated: created,
		SDLConfig:    sdlConfig,
	}, nil
}

// injectLinux handles native Linux games
func injectLinux(insp *pe.InspectionResult, gp *gamepad.Info) (*InjectResult, error) {
	sdlConfig := GenerateSDLConfig(insp, gp)

	// For native Linux, we just provide the SDL config string
	// User can add it to their environment or game launch options
	return &InjectResult{
		Success:   true,
		Message:   "Generated SDL_GAMECONTROLLERCONFIG for native Linux game",
		FilesCreated: []string{},
		SDLConfig: sdlConfig,
	}, nil
}

// Revert removes all files created by PadBridge using the manifest
func Revert(gameDir string) error {
	manifestPath := filepath.Join(gameDir, ".padbridge.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no PadBridge manifest found in %s", gameDir)
		}
		return err
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}

	var errors []string
	for _, file := range manifest.Files {
		path := filepath.Join(gameDir, file)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			errors = append(errors, fmt.Sprintf("%s: %v", file, err))
		}
	}

	// Remove manifest itself
	os.Remove(manifestPath)

	if len(errors) > 0 {
		return fmt.Errorf("some files could not be removed: %s", strings.Join(errors, "; "))
	}
	return nil
}

// GenerateSDLConfig creates the SDL_GAMECONTROLLERCONFIG string
func GenerateSDLConfig(insp *pe.InspectionResult, gp *gamepad.Info) string {
	// SDL2 format: <GUID>,<Name>,<mappings>,platform:<platform>,
	// We'll generate a basic mapping from the profile or defaults
	mappings := buildSDLMapping(gp)

	name := strings.ReplaceAll(gp.Name, ",", ";")
	platform := "Linux"
	if insp.IsWindowsPE {
		platform = "Windows"
	}

	return fmt.Sprintf("%s,%s,%s,platform:%s,", gp.SDLGUID, name, mappings, platform)
}

func buildSDLMapping(gp *gamepad.Info) string {
	// Basic default mapping for generic gamepad
	// This would be enhanced with actual profile data
	var parts []string

	// Standard face buttons (A, B, X, Y)
	parts = append(parts, "a:b0", "b:b1", "x:b2", "y:b3")
	// Shoulders
	parts = append(parts, "leftshoulder:b4", "rightshoulder:b5")
	// Triggers
	parts = append(parts, "lefttrigger:b6", "righttrigger:b7")
	// Back/Start
	parts = append(parts, "back:b8", "start:b9")
	// Thumbsticks
	parts = append(parts, "leftstick:b10", "rightstick:b11")
	// D-pad
	parts = append(parts, "dpup:b12", "dpdown:b13", "dpleft:b14", "dpright:b15")
	// Axes
	parts = append(parts, "leftx:a0", "lefty:a1", "rightx:a2", "righty:a3")
	parts = append(parts, "lefttrigger:a4", "righttrigger:a5")

	return strings.Join(parts, ",")
}

func generateX360CEIni(gp *gamepad.Info, profileMap map[string]string) string {
	// ProductGuid format: PID+VID-0000-0000-504944564944 (little-endian PID+VID + fixed suffix)
	productGuid := fmt.Sprintf("%04X%04X-0000-0000-504944564944", gp.ProductID, gp.VendorID)

	// InstanceGuid - use SDL GUID with dashes
	instanceGuid := formatGUIDWithDashes(gp.SDLGUID)

	var sb strings.Builder
	sb.WriteString("[General]\n")
	sb.WriteString("Version=1\n")
	sb.WriteString(fmt.Sprintf("ProductName=%s\n", escapeIniValue(gp.Name)))
	sb.WriteString(fmt.Sprintf("ProductGuid=%s\n", productGuid))
	sb.WriteString(fmt.Sprintf("InstanceGuid=%s\n", instanceGuid))
	sb.WriteString("\n")

	// Build mapping from profile or defaults
	mapping := buildX360CEMapping(profileMap)

	for k, v := range mapping {
		sb.WriteString(fmt.Sprintf("%s=%s\n", k, v))
	}

	return sb.String()
}

func formatGUIDWithDashes(guid string) string {
	if len(guid) != 32 {
		return guid
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		guid[0:8], guid[8:12], guid[12:16], guid[16:20], guid[20:32])
}

func escapeIniValue(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}

func buildX360CEMapping(profileMap map[string]string) map[string]string {
	// Default mapping for x360ce
	defaults := map[string]string{
		"A":           "B0",
		"B":           "B1",
		"X":           "B2",
		"Y":           "B3",
		"LeftShoulder": "B4",
		"RightShoulder": "B5",
		"LeftTrigger":  "B6",
		"RightTrigger": "B7",
		"Back":         "B8",
		"Start":        "B9",
		"LeftThumb":    "B10",
		"RightThumb":   "B11",
		"DPadUp":       "B12",
		"DPadDown":     "B13",
		"DPadLeft":     "B14",
		"DPadRight":    "B15",
		"LeftX":        "A0",
		"LeftY":        "A1",
		"RightX":       "A2",
		"RightY":       "A3",
		"TriggerLeft":  "A4",
		"TriggerRight": "A5",
	}

	// Override with profile if provided
	for k, v := range profileMap {
		if v != "" {
			defaults[k] = strings.ToUpper(v)
		}
	}
	return defaults
}

func generatePlayScript(insp *pe.InspectionResult, gp *gamepad.Info, profileMap map[string]string) string {
	sdlConfig := GenerateSDLConfig(insp, gp)

	// Build WINEDLLOVERRIDES from target DLLs
	var overrides []string
	for _, dll := range insp.TargetDLLs {
		overrides = append(overrides, fmt.Sprintf("%s=n,b", strings.TrimSuffix(dll, ".dll")))
	}
	overrideStr := strings.Join(overrides, ";")

	var sb strings.Builder
	sb.WriteString("#!/bin/bash\n")
	sb.WriteString("# PadBridge generated wrapper script\n")
	sb.WriteString("# Run this script to launch the game with XInput wrapper\n\n")
	sb.WriteString("set -e\n\n")
	sb.WriteString(fmt.Sprintf("export WINEDLLOVERRIDES=\"%s\"\n", overrideStr))
	sb.WriteString(fmt.Sprintf("export SDL_GAMECONTROLLERCONFIG=\"%s\"\n\n", sdlConfig))
	sb.WriteString("# Launch the game\n")
	sb.WriteString(fmt.Sprintf("cd \"%s\"\n", insp.GameDir))

	// Find the main executable
	exeName := filepath.Base(insp.Path)
	sb.WriteString(fmt.Sprintf("exec wine \"%s\" \"$@\"\n", exeName))

	return sb.String()
}