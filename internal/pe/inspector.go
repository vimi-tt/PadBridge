package pe

import (
	"debug/pe"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InspectionResult holds the result of game executable inspection
type InspectionResult struct {
	Path           string
	IsWindowsPE    bool
	Arch           string
	ImportedDLLs   []string
	TargetDLLs     []string
	AntiCheatAlert string
	GameDir        string
}

// XInput DLLs we care about
var xinputDLLs = []string{
	"xinput1_3.dll",
	"xinput1_4.dll",
	"xinput9_1_0.dll",
	"dinput8.dll",
	"xinput.dll",
}

// Anti-cheat folders to detect
var antiCheatFolders = []string{
	"EasyAntiCheat",
	"BattlEye",
	"EasyAntiCheat_EOS",
	"BEService",
}

// InspectGame analyzes a game executable or directory
func InspectGame(path string) (*InspectionResult, error) {
	// Resolve absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	// If it's a directory, look for executables inside
	if info.IsDir() {
		return inspectDirectory(absPath)
	}

	return inspectFile(absPath)
}

func inspectDirectory(dir string) (*InspectionResult, error) {
	// Look for .exe files in the directory
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var exePath string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".exe") {
			exePath = filepath.Join(dir, e.Name())
			break
		}
	}

	// If no .exe found, treat as Linux native
	if exePath == "" {
		return &InspectionResult{
			Path:        dir,
			IsWindowsPE: false,
			Arch:        "linux",
			GameDir:     dir,
			AntiCheatAlert: checkAntiCheat(dir),
		}, nil
	}

	result, err := inspectFile(exePath)
	if err != nil {
		return nil, err
	}
	result.GameDir = dir
	result.AntiCheatAlert = checkAntiCheat(dir)
	return result, nil
}

func inspectFile(filePath string) (*InspectionResult, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Try to parse as PE
	peFile, err := pe.Open(filePath)
	if err != nil {
		// Not a valid PE, treat as Linux native
		return &InspectionResult{
			Path:        filePath,
			IsWindowsPE: false,
			Arch:        "linux",
			GameDir:     filepath.Dir(filePath),
			AntiCheatAlert: checkAntiCheat(filepath.Dir(filePath)),
		}, nil
	}
	defer peFile.Close()

	// Determine architecture
	arch := "unknown"
	switch peFile.FileHeader.Machine {
	case pe.IMAGE_FILE_MACHINE_I386:
		arch = "x86"
	case pe.IMAGE_FILE_MACHINE_AMD64:
		arch = "x64"
	case pe.IMAGE_FILE_MACHINE_ARM64:
		arch = "arm64"
	default:
		arch = fmt.Sprintf("0x%04x", peFile.FileHeader.Machine)
	}

	// Get imported DLLs
	imported := getImportedDLLs(peFile)

	// Filter for XInput/DirectInput DLLs
	target := filterTargetDLLs(imported)

	// If no XInput DLLs imported, default to xinput1_3.dll
	if len(target) == 0 {
		target = []string{"xinput1_3.dll"}
	}

	gameDir := filepath.Dir(filePath)

	return &InspectionResult{
		Path:           filePath,
		IsWindowsPE:    true,
		Arch:           arch,
		ImportedDLLs:   imported,
		TargetDLLs:     target,
		AntiCheatAlert: checkAntiCheat(gameDir),
		GameDir:        gameDir,
	}, nil
}

func getImportedDLLs(peFile *pe.File) []string {
	libs, err := peFile.ImportedLibraries()
	if err != nil {
		return []string{}
	}
	var dlls []string
	for _, lib := range libs {
		dlls = append(dlls, strings.ToLower(lib))
	}
	return dlls
}

func filterTargetDLLs(imported []string) []string {
	targetSet := make(map[string]bool)
	for _, dll := range imported {
		for _, target := range xinputDLLs {
			if strings.EqualFold(dll, target) {
				targetSet[target] = true
			}
		}
	}
	var result []string
	for _, target := range xinputDLLs {
		if targetSet[target] {
			result = append(result, target)
		}
	}
	return result
}

func checkAntiCheat(gameDir string) string {
	entries, err := os.ReadDir(gameDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		for _, ac := range antiCheatFolders {
			if strings.EqualFold(name, ac) {
				return ac
			}
		}
	}
	return ""
}

// ErrNotWindowsPE is returned when the file is not a valid Windows PE
var ErrNotWindowsPE = errors.New("not a Windows PE executable")