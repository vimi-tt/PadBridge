# PadBridge

**PadBridge** is a Linux desktop application that bridges generic DirectInput/HID gamepads to XInput (Xbox 360 controller) and SDL2 Gamepad APIs. It automatically detects connected gamepads, inspects game executables (Windows PE under Wine/Proton or native Linux), and injects the necessary wrapper DLLs and configuration with one click — plus clean revert.

## Features

- 🎮 **Auto-detect gamepads** — Scans `/dev/input/js*`, reads kernel metadata, computes official SDL2 GUID
- 🔍 **Inspect game executables** — Detects Windows PE (x86/x64) vs native Linux, lists imported XInput/DirectInput DLLs, warns about anti-cheat
- 💉 **One-click injection** — Copies architecture-matched `xinput1_3.dll` wrapper, generates `x360ce.ini`, creates `play_padbridge.sh` with `WINEDLLOVERRIDES` and `SDL_GAMECONTROLLERCONFIG`
- 🔄 **Clean revert** — Removes all injected files via hidden manifest `.padbridge.json`
- 📊 **Live gamepad tester** — Real-time button/axis visualization from `/dev/input/jsX` events
- 📦 **AppImage packaging** — Universal Linux binary, runs on glibc 2.31+ (Ubuntu 20.04+)

## Screenshots

*Coming soon*

## Requirements

### Build Dependencies (Ubuntu/Debian)
```bash
sudo apt-get install -y \
    golang-go \
    libwebkit2gtk-4.0-dev \
    libgtk-3-dev \
    wget \
    appimagetool  # or download from AppImageKit releases
```

### Runtime Dependencies
- glibc 2.31+ (Ubuntu 20.04+, Debian 11+, Fedora 34+, Arch)
- `webkit2gtk-4.0` (provided by desktop environment)
- User must be in `input` group for `/dev/input/js*` access:
  ```bash
  sudo usermod -a -G input $USER
  # Log out and back in
  ```

## Building

### 1. Install Wails CLI
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH=$PATH:$(go env GOPATH)/bin
```

### 2. Build the binary
```bash
cd PadBridge
wails build -clean -ldflags="-s -w"
```
Output: `build/bin/padbridge`

### 3. Build AppImage
```bash
chmod +x build-appimage.sh
./build-appimage.sh
```
Output: `build/PadBridge-x86_64.AppImage`

## Required: x360ce DLLs

**The embedded DLLs are placeholders.** You must replace them with real x360ce wrapper DLLs:

1. Download from: https://github.com/x360ce/x360ce/releases
2. Extract `xinput1_3.dll` (32-bit) → `assets/x86/xinput1_3.dll`
3. Extract `xinput1_3.dll` (64-bit) → `assets/x64/xinput1_3.dll`
4. Rebuild the application

The DLLs must implement the XInput 1.3 API (x360ce's open-source wrapper is recommended).

## Usage

1. **Launch PadBridge** — Run the AppImage or binary
2. **Select Gamepad** — Choose from detected `/dev/input/js*` devices, click Refresh if needed
3. **Test Live** — Press buttons/move sticks to see real-time visualization
4. **Select Game** — Click "Escolher Executável / Pasta", pick the game's `.exe` or folder
5. **Choose Profile** — Auto-detects by VID:PID, or select manual profile
6. **Inject** — Click "Injetar Configuração" to copy DLLs and generate configs
7. **Launch Game** — For Wine/Proton games, run `play_padbridge.sh` in the game folder
8. **Revert** — Click "Reverter / Limpar" to remove all injected files

## Architecture

```
PadBridge/
├── main.go                      # Wails entry point, method bindings
├── internal/
│   ├── gamepad/linux.go         # /dev/input/js* scan, sysfs, SDL2 GUID, live reader
│   ├── pe/inspector.go          # debug/pe parse, arch detect, imports, anti-cheat
│   └── injector/inject.go       # DLL copy, x360ce.ini, play_padbridge.sh, manifest
├── frontend/
│   ├── index.html               # 3-section UI
│   ├── style.css                # Dark theme, CSS variables, 520x660
│   └── main.js                  # Wails bindings, event handling
├── assets/
│   ├── x86/xinput1_3.dll        # 32-bit wrapper (PLACEHOLDER - replace!)
│   ├── x64/xinput1_3.dll        # 64-bit wrapper (PLACEHOLDER - replace!)
│   └── profiles.json            # Built-in VID:PID → mapping profiles
├── build-appimage.sh            # AppImage builder script
├── padbridge.desktop            # Desktop entry
├── padbridge.svg                # Icon
├── AppRun                       # AppImage entry point
└── wails.json                   # Wails config
```

## Supported Profiles (assets/profiles.json)

- Logitech F310/F510/F710 (XInput & DirectInput modes)
- 8BitDo Pro 2 / SN30 Pro+
- Xbox 360 Wired / Wireless
- Xbox One / Series X|S (Bluetooth)
- DualShock 4 / DualSense (PS5)
- Nintendo Switch Pro Controller
- Generic Dual Analog (fallback)

## Anti-Cheat Warning

PadBridge detects `EasyAntiCheat` and `BattlEye` folders and shows a warning. Injection **may not work** and **could trigger bans** in protected games. Use at your own risk.

## SDL_GAMECONTROLLERCONFIG

For native Linux games or manual setup, copy the generated string:
```
<GUID>,<Name>,a:b0,b:b1,x:b2,y:b3,leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7,back:b8,start:b9,leftstick:b10,rightstick:b11,dpup:b12,dpdown:b13,dpleft:b14,dpright:b15,leftx:a0,lefty:a1,rightx:a2,righty:a3,lefttrigger:a4,righttrigger:a5,platform:Linux,
```

Add to your environment or game launch options:
```bash
export SDL_GAMECONTROLLERCONFIG="<string>"
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| "Permission denied" on `/dev/input/js*` | Add user to `input` group, re-login |
| No gamepads detected | Check `ls /dev/input/js*`, verify kernel `joydev` module |
| Injection fails | Ensure game directory is writable, check anti-cheat warning |
| Game doesn't recognize controller | Verify correct architecture (x86 vs x64), check `play_padbridge.sh` |
| AppImage won't run | Install `libfuse2`, make executable: `chmod +x *.AppImage` |

## License

MIT License — See LICENSE file (not included, add your own)

## Credits

- [x360ce](https://github.com/x360ce/x360ce) — Open-source XInput wrapper DLLs
- [Wails](https://wails.io/) — Go + WebView framework
- [SDL2 Gamepad Database](https://github.com/gabomdq/SDL_GameControllerDB) — Mapping reference

---

**Built with Go 1.22+, Wails v2.17, pure stdlib (zero cgo)**