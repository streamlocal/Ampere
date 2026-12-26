# Ampere

**Ampere** is a lightweight, native cross-platform (**macOS** & **Windows**) desktop battery, thermal, and per-process power monitor built with **Go**, **Wails v2**, and direct OS bindings (**IOKit / `proc_pid_rusage`** on macOS; **`powrprof.dll` / WMI / Win32** on Windows) — styled with a translucent Mica / Dark Aqua UI (`420×680`).

<p align="center">
  <img src="docs/screenshots/ampere-demo.gif" alt="Ampere live telemetry demo" width="320" />
</p>

## Screenshots

| Battery (Live Chart) | System Temperatures | Per-Process Power |
| :---: | :---: | :---: |
| <img src="docs/screenshots/battery.png" alt="Ampere Battery tab on macOS" width="250" /> | <img src="docs/screenshots/temps.png" alt="Ampere Temps tab on macOS" width="250" /> | <img src="docs/screenshots/processes.png" alt="Ampere Processes tab on macOS" width="250" /> |

*(Captured live on macOS Dark Aqua; Windows builds render the same layout with native Windows 11 Mica translucency.)*

## Downloads

Prebuilt binaries are hosted exclusively on [GitHub Releases](https://github.com/streamlocal/Ampere/releases) (compiled directly from source by GitHub Actions).

| Windows (`amd64`) | macOS (`arm64` / Apple Silicon) |
| --- | --- |
| **[Download Ampere.exe](https://github.com/streamlocal/Ampere/releases/latest/download/Ampere.exe)** | **[Download Ampere-macOS.zip](https://github.com/streamlocal/Ampere/releases/latest/download/Ampere-macOS.zip)** |
| Standalone Windows executable | Ad-hoc signed `Ampere.app` bundle (no `sudo` required) |

### Package Managers
- **macOS (Homebrew):**
  ```sh
  brew tap streamlocal/tap
  brew install --cask ampere
  ```
- **Windows (Winget — manifest in `packaging/winget/`):**
  ```powershell
  winget install streamlocal.Ampere
  ```

> **macOS Gatekeeper note:** If macOS prompts on first launch for an unverified developer build, run `xattr -cr /Applications/Ampere.app` (or wherever `Ampere.app` is located).

## Why Ampere? (Native Go Footprint)

Unlike Electron-based monitors that bundle a full Chromium runtime (~150–300 MB disk, 150+ MB RAM), Ampere compiles to a single native binary and uses the OS WebView (`WKWebView` on macOS, `WebView2` on Windows):

- **macOS binary size:** `8.7 MB` (`3.7 MB` zipped in `Ampere-macOS.zip`)
- **Go process physical footprint:** `~12 MB` private memory (`ri_phys_footprint`, measured on macOS; `~1%` active polling CPU)
- **Zero elevated privileges:** No `sudo`, no root helper daemon, and no Accessibility permissions required

## Features

- **Battery Monitor (`Battery` tab)**
  - Real-time charge / discharge power rate (`W` / `mW`) and power state (`Charging`, `Discharging`, `AC Plugged In`, `Unknown`)
  - Battery level (`%`), live voltage (`V`), full charge capacity (`mWh`), and estimated time remaining / time to full
  - Live `Power Activity` area chart (`recharts`) tracking up to 120 samples at 1-second intervals
- **System Temperatures (`Temps` tab)**
  - **macOS:** Reads Apple Silicon thermal sensors directly via `IOHIDEventSystemClient` (`CPU / GPU`, `Charger / Power`, `System / Memory`, `SSD / Storage`, `Ambient / Battery`), with `AppleSmartBattery` fallback
  - **Windows:** Queries WMI (`Win32_PerfFormattedData_Counters_ThermalZoneInformation`)
  - Sorted hottest-first with state classification (`Cold`, `Cool`, `Normal`, `Warm`, `Hot`, `Extremely Hot`)
- **Per-Process Power (`Processes` tab)**
  - **macOS:** Samples nanojoule energy deltas (`ri_energy_nj`), Mach CPU time, and physical memory footprint (`ri_phys_footprint`) via `proc_pid_rusage` (`RUSAGE_INFO_V6`) without `sudo`
  - **Windows:** Samples per-process CPU time (`GetProcessTimes`) and memory (`GetProcessMemoryInfo`) via Win32 APIs and apportions active system power draw without admin privileges
- **Battery-less desktops:** The Battery tab shows unavailable telemetry while the Temps and Processes tabs remain accessible. Windows process-power values use a CPU-based estimate when battery discharge data is unavailable.

## Source Architecture

- `main.go` — Wails v2 entrypoint with Windows Mica and macOS Dark Aqua vibrancy options
- `app.go` & `types.go` — Bound Wails methods (`GetBatteryStats`, `GetSystemTemperatures`, `GetProcessPowerStats`) and shared telemetry structs
- `battery_darwin.go` / `temps_darwin.go` / `processes_darwin.go` — macOS CGo (`IOKit`, `IOHIDEventSystemClient`, `libproc`) backend
- `battery_windows.go` / `temps_windows.go` / `processes_windows.go` — Windows (`powrprof.dll`, WMI, `kernel32.dll`, `psapi.dll`) backend
- `backend_darwin_test.go` — Live macOS battery, thermal, and per-process telemetry tests
- `frontend/` — React 18 + TypeScript + Vite + Tailwind CSS UI
- `build-mac.sh` — Builds, bundles, and ad-hoc signs `build/bin/Ampere.app` without `sudo` or Wails CLI
- `.github/workflows/release.yml` — Automated macOS + Windows release builds on `v*` tags
- `packaging/` — Homebrew cask (`packaging/homebrew/`) and Winget manifests (`packaging/winget/`)

## Building from Source

### macOS
Prerequisites: macOS with Xcode Command Line Tools and Go 1.23+ (plus Node.js 20+ if modifying `frontend/`).

```sh
cd frontend && npm ci && npm run build && cd ..
./build-mac.sh
```

Outputs `build/bin/Ampere.app`.

### Windows
Prerequisites: Windows, Go 1.23+, Node.js 20+, and Wails CLI v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0`).

```sh
cd frontend && npm ci && cd ..
wails build
```

Outputs `build/bin/Ampere.exe`.

## License

[MIT](./LICENSE) © 2026 Alex Kuszewski
