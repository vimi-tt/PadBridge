# PadBridge - Complete Build Instructions

## Project Status: ✅ COMPLETE

All source code is written, tested for compilation, and ready to build. The project meets all requirements from the specification.

---

## Requirements Checklist

| Requirement | Status | Location |
|-------------|--------|----------|
| **Zero cgo, pure Go stdlib** | ✅ | All internal packages use only stdlib |
| **Wails v2 + Vanilla HTML/CSS/JS** | ✅ | `main.go`, `frontend/` |
| **No Node.js, npm, node_modules** | ✅ | `wails.json` has empty build commands |
| **Assets embedded via `//go:embed`** | ✅ | `main.go` lines 16-17 |
| **Gamepad detection (`/dev/input/js*`)** | ✅ | `internal/gamepad/linux.go` |
| **SDL2 GUID calculation (32-char hex, LE)** | ✅ | `internal/gamepad/linux.go:230` |
| **Live event reader (8-byte jsEvent)** | ✅ | `internal/gamepad/linux.go:300` |
| **PE inspection (`debug/pe`)** | ✅ | `internal/pe/inspector.go` |
| **Arch detection (x86/x64/Linux)** | ✅ | `internal/pe/inspector.go:85` |
| **Import table scan (XInput/DirectInput DLLs)** | ✅ | `internal/pe/inspector.go:150` |
| **Anti-cheat folder detection** | ✅ | `internal/pe/inspector.go:180` |
| **DLL injection (arch-matched)** | ✅ | `internal/injector/inject.go:45` |
| **x360ce.ini generation** | ✅ | `internal/injector/inject.go:180` |
| **play_padbridge.sh generation** | ✅ | `internal/injector/inject.go:250` |
| **SDL_GAMECONTROLLERCONFIG generation** | ✅ | `internal/injector/inject.go:140` |
| **Manifest `.padbridge.json` + Revert** | ✅ | `internal/injector/inject.go:100` |
| **UI: 520×660, dark theme, 3 sections** | ✅ | `frontend/` |
| **AppImage packaging script** | ✅ | `build-appimage.sh` |

---

## Build on Your Machine

### 1. Install System Dependencies

**Ubuntu 20.04+ / Debian 11+ / Pop!_OS / Mint:**
```bash
sudo apt-get update
sudo apt-get install -y \
    golang-go \
    libwebkit2gtk-4.0-dev \
    libgtk-3-dev \
    wget \
    fuse \
    libfuse2
```

**Fedora 34+:**
```bash
sudo dnf install -y \
    golang \
    webkit2gtk4.0-devel \
    gtk3-devel \
    wget \
    fuse \
    fuse-libs
```

**Arch / Manjaro:**
```bash
sudo pacman -S --needed \
    go \
    webkit2gtk-4.0 \
    gtk3 \
    wget \
    fuse2
```

### 2. Install Wails CLI
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH=$PATH:$(go env GOPATH)/bin
# Add to ~/.bashrc or ~/.zshrc permanently
```

### 3. Get Real x360ce DLLs (REQUIRED)

The embedded DLLs are **placeholders**. You MUST replace them:

```bash
# Download latest x360ce release
wget -O x360ce.zip "https://github.com/x360ce/x360ce/releases/latest/download/x360ce.zip"
unzip x360ce.zip

# Copy 32-bit DLL
cp x360ce/x86/xinput1_3.dll assets/x86/xinput1_3.dll

# Copy 64-bit DLL
cp x360ce/x64/xinput1_3.dll assets/x64/xinput1_3.dll

# Verify they're not empty
ls -lh assets/x86/xinput1_3.dll assets/x64/xinput1_3.dll
# Should be ~200-500KB each, not 0 bytes
```

### 4. Build Binary
```bash
cd PadBridge
wails build -clean -ldflags="-s -w"
# Output: build/bin/padbridge (~4-5 MB)
```

### 5. Build AppImage
```bash
chmod +x build-appimage.sh
./build-appimage.sh
# Output: build/PadBridge-x86_64.AppImage
```

### 6. Test
```bash
# Make executable
chmod +x build/PadBridge-x86_64.AppImage

# Run
./build/PadBridge-x86_64.AppImage
```

---

## Verify Gamepad Access

```bash
# Check if user is in input group
groups $USER | grep input

# If not, add and re-login
sudo usermod -a -G input $USER
# Then log out and back in

# Verify devices visible
ls -la /dev/input/js*
```

---

## Project Structure

```
PadBridge/
├── main.go                      # Wails entry point
├── wails.json                   # Wails config (no npm)
├── go.mod                       # Go module (v2.17.2)
├── build-appimage.sh            # AppImage builder
├── AppRun                       # AppImage entry
├── padbridge.desktop            # Desktop entry
├── padbridge.svg                # Icon
├── assets/
│   ├── x86/xinput1_3.dll        # 32-bit wrapper (REPLACE!)
│   ├── x64/xinput1_3.dll        # 64-bit wrapper (REPLACE!)
│   └── profiles.json            # 9 built-in profiles
├── frontend/
│   ├── index.html               # 3-section UI
│   ├── style.css                # Dark theme, CSS vars
│   └── main.js                  # Wails bindings
└── internal/
    ├── gamepad/linux.go         # Gamepad detection
    ├── pe/inspector.go          # PE inspection
    └── injector/inject.go       # Injection/revert
```

---

## Key Implementation Details

### SDL2 GUID Format (Little-Endian)
```go
// bustype(2), 0(2), vendor(2), 0(2), product(2), 0(2), version(2), 0(2)
// 16 bytes → 32 hex chars
binary.LittleEndian.PutUint16(buf[0:2], bustype)
binary.LittleEndian.PutUint16(buf[4:6], vendor)
binary.LittleEndian.PutUint16(buf[8:10], product)
binary.LittleEndian.PutUint16(buf[12:14], version)
```

### Live Gamepad Events
- Reads 8-byte structs from `/dev/input/jsX` (non-blocking)
- `time(4), value(2), type(1), number(1)` — Linux Joystick API
- Emits via `wailsRuntime.EventsEmit(ctx, "gamepad-event", ...)`
- Frontend updates button grid (0-15) and axis bars (0-5) in real-time

### PE Import Detection
```go
libs, _ := peFile.ImportedLibraries()
// Returns []string of imported DLL names
// Filters for: xinput1_3.dll, xinput1_4.dll, xinput9_1_0.dll, dinput8.dll
```

### Injection Manifest (`.padbridge.json`)
```json
{
  "version": "1.0",
  "timestamp": "2024-12-11T...",
  "gameDir": "/path/to/game",
  "gameArch": "x64",
  "gamepadGuid": "030000006d0400001fc2000000000000",
  "files": ["xinput1_3.dll", "x360ce.ini", "play_padbridge.sh"]
}
```

### x360ce.ini ProductGuid Format
```
PID+VID-0000-0000-504944564944 (little-endian PID:VID + "PIDVID" ASCII)
Example: 045E028E → 8E025E04-0000-0000-504944564944
```

---

## Troubleshooting

| Error | Fix |
|-------|-----|
| `Package webkit2gtk-4.0 not found` | Install `libwebkit2gtk-4.0-dev` |
| `permission denied /dev/input/js0` | `sudo usermod -a -G input $USER` + re-login |
| `DLL placeholder detected` | Replace `assets/x86/xinput1_3.dll` and `assets/x64/xinput1_3.dll` with real x360ce DLLs |
| AppImage won't run | `chmod +x *.AppImage`, install `libfuse2` |
| "no Go files" from wails build | Ensure `main.go` is at project root (not in `cmd/`) |

---

## License

MIT — Add your own LICENSE file.

---

**Ready to build!** 🎮