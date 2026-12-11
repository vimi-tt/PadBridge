# PadBridge Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a complete Linux desktop app (Go + Wails v2, vanilla frontend) that detects gamepads, inspects game executables, injects XInput wrappers, and packages as AppImage.

**Architecture:** Modular Go backend (gamepad detection, PE inspection, injector) + embedded vanilla HTML/CSS/JS frontend via Wails v2. Zero cgo, pure stdlib. Assets embedded via `//go:embed`.

**Tech Stack:** Go 1.22+, Wails v2.10+, `debug/pe`, `embed`, `syscall`, vanilla JS/CSS/HTML, `appimagetool` for packaging.

**Spec:** `docs/superpowers/specs/2024-12-11-padbridge-design.md`

## Global Constraints

- Zero cgo: only Go stdlib + Wails runtime
- Frontend: single `index.html`, `style.css`, `main.js` in `frontend/`, no npm
- Assets embedded via `//go:embed assets/...`
- Window: 520×660, dark theme, CSS variables
- SDL2 GUID: 32 hex chars, little-endian: bustype,0,vendor,0,product,0,version,0
- AppImage via `build-appimage.sh` script

## Review Focus

1. **Gamepad path permissions** — `/dev/input/js*` may require `input` group; app should handle `EACCES` gracefully with clear UI message.
2. **PE parsing malformed binaries** — `debug/pe` may panic on truncated/corrupt files; must recover and treat as native Linux.
3. **Anti-cheat false positives** — Folder name match only; must not block injection, only warn.
4. **Manifest cleanup completeness** — `Revert` must remove exactly what `Inject` created, no more, no less.
5. **AppImage runtime dependencies** — Binary must run on glibc 2.31+ (Ubuntu 20.04+ baseline); no external .so dependencies beyond libc.

---

### Task 1: Project Scaffold & Go Module

**Files:**
- Create: `go.mod`
- Create: `wails.json`
- Create: `cmd/padbridge/main.go`
- Create: `frontend/index.html`
- Create: `frontend/style.css`
- Create: `frontend/main.js`
- Create: `assets/profiles.json`
- Create: `assets/x86/xinput1_3.dll` (placeholder)
- Create: `assets/x64/xinput1_3.dll` (placeholder)
- Create: `build-appimage.sh`
- Create: `padbridge.desktop`
- Create: `padbridge.svg`
- Create: `AppRun`

**Interfaces:**
- Produces: Go module `github.com/user/padbridge`, Wails config, entry point, embedded assets structure.

- [ ] **Step 1: Write `go.mod`** with module name and Wails v2 dependency
- [ ] **Step 2: Write `wails.json`** configuring frontend dir, no build command, binary name
- [ ] **Step 3: Write `cmd/padbridge/main.go`** with `//go:embed` for assets/frontend, Wails app creation, method binding
- [ ] **Step 4: Write minimal `frontend/index.html`** with 3 sections structure
- [ ] **Step 5: Write `frontend/style.css`** with CSS variables, dark theme, 520×660 layout
- [ ] **Step 6: Write `frontend/main.js`** with Wails runtime bind stubs
- [ ] **Step 7: Write `assets/profiles.json`** with sample profiles
- [ ] **Step 8: Create placeholder DLL files** (empty, documented)
- [ ] **Step 9: Write `build-appimage.sh`** compile + AppDir + appimagetool
- [ ] **Step 10: Write `padbridge.desktop`, `padbridge.svg`, `AppRun`**
- [ ] **Step 11: Run `wails build`** to verify scaffold compiles

---

### Task 2: Gamepad Detection Module (`internal/gamepad/linux.go`)

**Files:**
- Create: `internal/gamepad/linux.go`
- Create: `internal/gamepad/linux_test.go`

**Interfaces:**
- Consumes: None (stdlib only)
- Produces: `ListGamepads() []GamepadInfo`, `StartGamepadReader(path string) error`, `StopGamepadReader(path string)`, `runtime.EventsEmit("gamepad-event", GamepadEvent)`

- [ ] **Step 1: Write failing test** for `parseSysfs` (vendor, product, bustype, version → SDL GUID)
- [ ] **Step 2: Run test** → FAIL
- [ ] **Step 3: Implement `ListGamepads()`** scanning `/dev/input/js*`, reading `/sys/class/input/jsX/device/`
- [ ] **Step 4: Implement SDL2 GUID calculation** (little-endian encoding per spec)
- [ ] **Step 5: Implement `StartGamepadReader`** goroutine reading 8-byte structs from `/dev/input/jsX`
- [ ] **Step 6: Implement event emit** via `runtime.EventsEmit`
- [ ] **Step 7: Run tests** → PASS
- [ ] **Step 8: Commit**

---

### Task 3: PE Inspector Module (`internal/pe/inspector.go`)

**Files:**
- Create: `internal/pe/inspector.go`
- Create: `internal/pe/inspector_test.go`

**Interfaces:**
- Consumes: `debug/pe`
- Produces: `InspectGame(path string) (*GameInspection, error)`

- [ ] **Step 1: Write failing test** for `InspectGame` on known PE fixtures (x86, x64, non-PE)
- [ ] **Step 2: Run test** → FAIL
- [ ] **Step 3: Implement `InspectGame`** opening file, `pe.Open`, checking `Machine` field
- [ ] **Step 4: Implement import table scan** for XInput/DirectInput DLLs
- [ ] **Step 5: Implement anti-cheat folder check** in game directory
- [ ] **Step 6: Handle non-PE gracefully** → return `arch: "linux"`
- [ ] **Step 7: Run tests** → PASS
- [ ] **Step 8: Commit**

---

### Task 4: Injector Module (`internal/injector/inject.go`)

**Files:**
- Create: `internal/injector/inject.go`
- Create: `internal/injector/inject_test.go`

**Interfaces:**
- Consumes: `embed` (for DLL assets), `GameInspection`, selected `GamepadInfo`, profile mapping
- Produces: `Inject(inspection *GameInspection, gamepad *GamepadInfo, profileMap map[string]string) (*InjectResult, error)`, `Revert(gameDir string) error`

- [ ] **Step 1: Write failing test** for `Inject` (Windows PE x64) and `Revert` round-trip
- [ ] **Step 2: Run test** → FAIL
- [ ] **Step 3: Implement `Inject` for Windows PE**:
  - Copy arch-matched DLL from embed to game dir with all required names
  - Generate `x360ce.ini` with ProductGuid, InstanceGuid, mapping
  - Generate `play_padbridge.sh` with WINEDLLOVERRIDES + SDL_GAMECONTROLLERCONFIG
  - Write `.padbridge.json` manifest
- [ ] **Step 4: Implement `Inject` for Linux native**: generate SDL config string only
- [ ] **Step 5: Implement `Revert`** reading manifest, removing listed files
- [ ] **Step 6: Run tests** → PASS
- [ ] **Step 7: Commit**

---

### Task 5: Backend Integration & Wails Bindings (`cmd/padbridge/main.go`)

**Files:**
- Modify: `cmd/padbridge/main.go`

**Interfaces:**
- Consumes: All three modules
- Produces: Bound methods: `GetGamepads`, `StartGamepadMonitor`, `StopGamepadMonitor`, `InspectGame`, `InjectConfig`, `RevertConfig`, `GetSDLConfigString`, `GetProfiles`

- [ ] **Step 1: Add imports** for internal modules
- [ ] **Step 2: Implement bound methods** calling modules, handling errors
- [ ] **Step 3: Add runtime event emission** for live gamepad events
- [ ] **Step 4: Test compile** → `wails build` succeeds

---

### Task 6: Frontend Implementation (`frontend/`)

**Files:**
- Modify: `frontend/index.html`
- Modify: `frontend/style.css`
- Modify: `frontend/main.js`

**Interfaces:**
- Consumes: Wails bound methods, `runtime.EventsOn("gamepad-event", ...)`
- Produces: Interactive UI with 3 sections, live gamepad display, file dialog, action buttons

- [ ] **Step 1: Build Section 1 (Gamepad)** — dropdown, refresh, live grid (buttons/axes), calibration modal
- [ ] **Step 2: Build Section 2 (Target Game)** — file dialog, badges, DLL list, anti-cheat banner
- [ ] **Step 3: Build Section 3 (Actions)** — Inject, Revert, Copy SDL Config, status toast
- [ ] **Step 4: Wire JS to Go bindings** — async calls, loading states, error handling
- [ ] **Step 5: Handle live events** — update button/axis visual state in real-time
- [ ] **Step 6: Test in dev mode** — `wails dev` (if available) or build + run

---

### Task 7: AppImage Packaging (`build-appimage.sh`)

**Files:**
- Modify: `build-appimage.sh` (make executable, complete implementation)

**Interfaces:**
- Consumes: Compiled binary, AppDir assets
- Produces: `PadBridge-x86_64.AppImage`

- [ ] **Step 1: Implement full script** — `wails build -clean -ldflags="-s -w"`, create AppDir, copy binary, desktop, icon, AppRun
- [ ] **Step 2: Run script** → produces working AppImage
- [ ] **Step 3: Test AppImage** — execute on clean system, verify all features work

---

### Task 8: End-to-End Verification & Polish

**Files:**
- Various (fixes)

**Interfaces:**
- Full app

- [ ] **Step 1: Test gamepad detection** with physical/virtual device
- [ ] **Step 2: Test PE inspection** with sample Windows .exe (x86/x64) and Linux binary
- [ ] **Step 3: Test injection** on Wine game directory (dry-run)
- [ ] **Step 4: Test revert** cleans up completely
- [ ] **Step 5: Test AppImage** portability
- [ ] **Step 6: Final review** — check all spec requirements met

---