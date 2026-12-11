# Ampere — macOS & Windows Source

## Overview
**Ampere** is a lightweight desktop battery and thermal monitoring utility built with **Wails v2** (Go backend + React/TypeScript frontend) styled with a dark translucent Mica / Fluent-inspired UI (`420×680`).

Originally built for Windows, this version adds a native **macOS** backend using direct `IOKit` (`AppleSmartBattery`) and `IOHIDEventSystemClient` CGo calls—requiring **no admin privileges, no `sudo`, and no Accessibility permissions**—while preserving the exact visual design and functionality.

## Features
- **Battery Monitor (`Battery` tab)**
  - Real-time charge / discharge power rate (`W` / `mW`) and power state (`Charging`, `Discharging`, `AC Plugged In`, `Unknown`)
  - Battery level (`%`), live voltage (`V`), full charge capacity (`mWh`), and estimated time to charged / remaining battery life
  - Live `Power Activity` area chart (`recharts`) tracking up to 120 samples (1-second polling interval)
- **System Temperatures (`Temps` tab)**
  - **macOS**: Reads Apple Silicon / macOS thermal sensors directly via `IOHIDEventSystemClient` (filtering calibration constants and grouping sensors into `CPU / GPU`, `Charger / Power`, `System / Memory`, `SSD / Storage`, `Ambient / Battery`), with `AppleSmartBattery` temperature fallback
  - **Windows**: Queries WMI (`Win32_PerfFormattedData_Counters_ThermalZoneInformation`)
  - Temperature states (`Cold`, `Cool`, `Normal`, `Warm`, `Hot`, `Extremely Hot`) sorted hottest-first

## Architecture & Key Files
- `main.go` — Wails v2 entrypoint with Windows Mica and macOS Dark Aqua translucent vibrancy window options
- `types.go` — Shared `BatteryStats`, `TemperatureStat`, and temperature state classification
- `app.go` — Go methods bound to the frontend (`GetBatteryStats`, `GetSystemTemperatures`)
- `battery_darwin.go` — macOS `IOKit` (`AppleSmartBattery`) battery telemetry (no sudo)
- `temps_darwin.go` — macOS `IOHIDEventSystemClient` thermal sensor telemetry (no sudo)
- `battery_windows.go` / `temps_windows.go` — Windows `powrprof.dll` + WMI backend (build-tagged)
- `frontend/` — React 18 + TypeScript + Vite + Tailwind CSS UI (prebuilt in `frontend/dist/`)
- `build-mac.sh` — Builds, bundles, and ad-hoc signs `build/bin/Ampere.app` on macOS without requiring `sudo` or the Wails CLI

## Building on macOS (No Admin / No Sudo)
### Prerequisites
- macOS with Xcode Command Line Tools (`clang`, `sips`, `iconutil`, `codesign`)
- Go 1.23+

### Build
```sh
./build-mac.sh
```
This outputs a ready-to-run, ad-hoc signed macOS application bundle at:
`build/bin/Ampere.app`
