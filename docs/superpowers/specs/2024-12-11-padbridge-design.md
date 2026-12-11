# PadBridge Design Document

## Intent and Why

Linux users struggle to use generic DirectInput/HID gamepads with games that only support XInput (Xbox 360 controller) or SDL2 gamepad mappings. Existing solutions like x360ce, SDL2-Gamepad-Tool, or manual xinput1_3.dll wrapper installation are fragmented, Windows-centric, require manual file management, and lack a unified GUI for Linux. PadBridge provides a single native Linux desktop app that auto-detects gamepads, inspects game executables (Windows PE under Wine/Proton or native Linux), and injects the correct XInput wrapper DLLs + configuration with one click — plus clean revert.

## Goals

1. **Auto-detect** all `/dev/input/js*` gamepads, read kernel metadata, compute official SDL2 GUID.
2. **Inspect** any game executable/folder: detect Windows PE (x86/x64) vs native Linux, list imported XInput/DirectInput DLLs, detect anti-cheat folders.
3. **Inject** correct architecture-matched `xinput1_3.dll` wrapper + `x360ce.ini` + `play_padbridge.sh` for Wine/Proton games; generate `SDL_GAMECONTROLLERCONFIG` string for native Linux.
4. **Revert** all injected files via hidden manifest `.padbridge.json`.
5. **Live gamepad tester** in UI showing real-time button/axis events from `/dev/input/jsX`.
6. **Zero cgo**, pure Go stdlib + Wails v2, vanilla HTML/CSS/JS frontend, embed assets, AppImage packaging.

## Non-Goals

- Kernel driver development (hidraw, uinput)
- Cloud profile sync / online database
- Game launcher integration (Steam, Heroic, Lutris APIs)
- macOS / Windows builds (Linux-only AppImage)

## Constraints

- **Go 1.22+**, Wails v2.10+
- **Zero cgo**: only `debug/pe`, `encoding/binary`, `embed`, `os`, `path/filepath`, `syscall`, `runtime` (Wails)
- Frontend: single `index.html`, `style.css`, `main.js` in `frontend/`, no Node/npm
- Assets embedded via `//go:embed assets/...`
- AppImage via `appimagetool` (external dependency at build time)
- Window size: 520×660, dark theme, CSS variables
- SDL2 GUID format: 32 hex chars, little-endian fields: `bustype, 0, vendor, 0, product, 0, version, 0`

## Approaches Considered

| Approach | Trade-offs | Decision |
|----------|------------|----------|
| **Wails v2 + Vanilla JS** (chosen) | Native Go backend, small binary, no Node, embedded frontend | ✅ Matches all constraints |
| Tauri + Rust | Requires Rust toolchain, more complex FFI | ❌ Not Go |
| Electron + Node | Heavy, requires Node/npm, large binary | ❌ Violates constraints |
| Pure Go + WebView (pkg/webview) | No Wails convenience (events, dialogs, build) | ❌ More boilerplate |
| CGO + libudev/libevdev | Violates zero-cgo constraint | ❌ |

## Architecture

```
cmd/padbridge/main.go          → Wails entry point, embed assets, bind Go methods
internal/gamepad/linux.go      → /dev/input/js* scan, sysfs read, SDL2 GUID, live event reader
internal/pe/inspector.go       → debug/pe parse, arch detect, import table scan, anti-cheat check
internal/injector/inject.go    → Copy DLLs, write x360ce.ini, play_padbridge.sh, SDL string, manifest
frontend/index.html            → 3 sections: Gamepad, Target Game, Actions
frontend/style.css             → Dark theme, CSS vars, compact layout
frontend/main.js               → Wails runtime bind, event listeners, UI state
assets/x86/xinput1_3.dll       → 32-bit XInput wrapper (placeholder, user provides real)
assets/x64/xinput1_3.dll       → 64-bit XInput wrapper (placeholder, user provides real)
assets/profiles.json           → Built-in VID:PID → button/axis mapping profiles
build-appimage.sh              → Compile, mount AppDir, generate AppImage
```

## Data Structures

### GamepadInfo (Go → JS)
```go
type GamepadInfo struct {
    Path        string   // /dev/input/js0
    Name        string   // "Generic USB Joystick"
    VendorID    uint16
    ProductID   uint16
    Version     uint16
    BusType     uint16
    SDLGUID     string   // 32-char hex
    IsXInput    bool     // Known Xbox/Windows.Gaming.Input device
    Axes        int
    Buttons     int
}
```

### GamepadEvent (live emit)
```go
type GamepadEvent struct {
    Path   string
    Type   uint8  // 01=button, 02=axis
    Number uint8
    Value  int16
    Time   uint32
}
```

### GameInspection (Go → JS)
```go
type GameInspection struct {
    Path            string
    IsWindowsPE     bool
    Arch            string // "x86", "x64", "linux"
    ImportedDLLs    []string
    TargetDLLs      []string // XInput DLLs game imports
    AntiCheatAlert  string   // "" or "EasyAntiCheat"/"BattlEye"
    GameDir         string
    HasManifest     bool
}
```

### InjectResult (Go → JS)
```go
type InjectResult struct {
    Success      bool
    Message      string
    FilesCreated []string
    SDLConfig    string
}
```

## Frontend Sections

1. **Gamepad Connected**: Dropdown of `/dev/input/js*`, Refresh button, live indicator grid (buttons 0-15, axes 0-5), calibration wizard button.
2. **Target Game**: File dialog (filter .exe + all files), shows badges (Windows x64 / x86 / Linux Native), DLL list, anti-cheat warning banner.
3. **Actions**: "Inject Config" (primary), "Revert/Clean" (enabled if manifest exists), "Copy SDL Config" button, status toast.

## Asset Notes

- `assets/x86/xinput1_3.dll` and `assets/x64/xinput1_3.dll` are **placeholders**. User must replace with real x360ce DLLs from https://github.com/x360ce/x360ce/releases
- `assets/profiles.json` contains built-in mappings for common controllers (Logitech F310, F710, 8BitDo, etc.)

## AppImage Structure

```
PadBridge.AppDir/
├── AppRun              → Executes embedded binary
├── padbridge.desktop   → Desktop entry
├── padbridge.svg       → Icon
└── usr/bin/padbridge   → Actual binary
```

## Security Considerations

- Warn but don't block on anti-cheat detection (EAC/BE)
- Manifest `.padbridge.json` only tracks files created by PadBridge
- No elevated privileges needed (user-writable game directories only)

## Approval

This design is approved for implementation. Proceed to writing the implementation plan.