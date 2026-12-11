# Ampere

**Ampere** is a lightweight cross-platform (**macOS** & **Windows**) desktop battery and thermal monitoring utility built with **Wails v2** (Go backend + React/TypeScript frontend) and styled with a dark translucent Mica / Dark Aqua UI (`420×680`).

## Downloads ([v1.0.0 Release](https://github.com/streamlocal/Ampere/releases/tag/v1.0.0))

| Windows (`amd64`) | macOS (`arm64` / Apple Silicon) |
| --- | --- |
| **[Download Ampere.exe](https://github.com/streamlocal/Ampere/releases/download/v1.0.0/Ampere.exe)** | **[Download Ampere-macOS.zip](https://github.com/streamlocal/Ampere/releases/download/v1.0.0/Ampere-macOS.zip)** |
| Standalone executable ([`Ampere.exe`](./Ampere.exe)) | Ad-hoc signed `Ampere.app` ([`Ampere.app`](./Ampere.app)) |

> **macOS note:** If macOS Gatekeeper blocks a downloaded copy of `Ampere.app` with an unverified developer prompt, run `xattr -cr Ampere.app` before opening.

## Features
- **Battery Monitor (`Battery` tab)**
  - Real-time charge / discharge power rate (`W` / `mW`) and power state (`Charging`, `Discharging`, `AC Plugged In`, `Unknown`)
  - Battery level (`%`), live voltage (`V`), full charge capacity (`mWh`), and estimated time to charged / remaining battery life
  - Live `Power Activity` area chart (`recharts`) tracking up to 120 samples (1-second polling interval)
- **System Temperatures (`Temps` tab)**
  - **macOS**: Reads Apple Silicon / macOS thermal sensors directly via `IOHIDEventSystemClient` (`CPU / GPU`, `Charger / Power`, `System / Memory`, `SSD / Storage`, `Ambient / Battery`), with `AppleSmartBattery` temperature fallback
  - **Windows**: Queries WMI (`Win32_PerfFormattedData_Counters_ThermalZoneInformation`)
  - Temperature states (`Cold`, `Cool`, `Normal`, `Warm`, `Hot`, `Extremely Hot`) sorted hottest-first

## Source Structure
- `main.go` — Wails v2 entrypoint with Windows Mica and macOS Dark Aqua translucent vibrancy options
- `app.go` & `types.go` — Bound Wails methods (`GetBatteryStats`, `GetSystemTemperatures`) and shared telemetry structs
- `battery_darwin.go` & `temps_darwin.go` — macOS `IOKit` (`AppleSmartBattery`) and `IOHIDEventSystemClient` CGo backend
- `battery_windows.go` & `temps_windows.go` — Windows `powrprof.dll` (`CallNtPowerInformation`) and WMI backend
- `backend_darwin_test.go` — macOS live telemetry tests
- `frontend/` — React 18 + TypeScript + Vite + Tailwind CSS UI (prebuilt assets included in `frontend/dist/`)
- `build/` — App icons, macOS `Info.plist` templates, and Windows manifest / NSIS installer templates
- `build-mac.sh` — Builds, bundles, and ad-hoc signs `build/bin/Ampere.app` on macOS without requiring `sudo` or the Wails CLI

## Building from Source

### macOS (No Admin / No `sudo`)
Prerequisites: macOS with Xcode Command Line Tools (`clang`, `sips`, `iconutil`, `codesign`) and Go 1.23+.

```sh
./build-mac.sh
```

Outputs a signed bundle at `build/bin/Ampere.app`.

### Windows
Prerequisites: Windows, Go 1.23+, Node.js & npm (if modifying `frontend/`), and Wails CLI v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```sh
cd frontend && npm install && cd ..
wails build
```

*(See [`DESCRIPTION.md`](./DESCRIPTION.md) for additional architecture notes.)*
