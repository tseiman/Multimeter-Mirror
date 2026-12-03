# Multimeter-Mirror

<img src="docs/images/readout.png" alt="Demo showing voltage, current, and power readings" width="640">

A fast desktop and mobile readout for a multimeter at your workbench. The current implementation
supports the **Rohde & Schwarz/HAMEG HMC8012** over LAN/SCPI. Other instruments are not implemented yet.

The primary target is **iOS**, supporting landscape and portrait orientations while sharing a Go/Fyne codebase with the desktop app.
The interface uses **German or English according to the device language**, with English as the fallback.
Restart the app after changing the language. Documentation and code comments are always written in
English unless explicitly requested otherwise.

## Version and platforms

Current version: **0.3.29 / Build 32**. The version file is [`VERSION`](VERSION).

| Platform | Status | Build |
| --- | --- | --- |
| iOS / iPadOS | Started on a physical iPhone; layout and more measurement combinations still need work | Xcode project or `python3 build_ios.py` |
| macOS | Working desktop app; preserve its accepted layout | `bash build-mac.sh` |
| Windows | Intended source compatibility; not tested on Windows yet | `./build-windows.ps1` in PowerShell with Go and GCC |
| Linux | Intended source compatibility; not tested on Linux yet | `bash build-linux.sh` with Go, GCC, and graphics headers |

See [docs/BUILD.md](docs/BUILD.md) for prerequisites, commands, and signing instructions.
Use this Git checkout and its Xcode project for development.

## Features

- Up to three readings in a dense, square VFD matrix font with fixed digit columns, a reserved sign slot, and a stable baseline.
- Optional range bar directly below the primary reading.
- Saved Auto / Man 1 / Man 2 / Man 3 layouts; missing requested readings appear as a dash.
- Local MEAS sources for the third manual row: power, six-value statistics, AC+DC RMS, dB, dBm, offset, limits, and CSV logging.
- Explicit secondary-unit selection through `?`; the label changes from unknown to the selected
  measurement, such as frequency or current.
- Connect to the saved instrument at startup; stop after three failures and wait for manual interaction.
- Close primary and secondary SCPI sockets when quitting. On iOS, optionally disconnect in the background and reconnect on return if previously active.
- Save the original instrument display locally as a PNG on request.
- Strictly read-only SCPI allowlist: no measurement-mode changes or persistent configuration writes.

## Quick start on macOS

Install the Go version specified in `go.mod` and the Xcode Command Line Tools, then run:

```bash
go test ./...
python3 scripts/version.py --check
go run ./cmd/multimetermirror --demo
bash build-mac.sh
```

For a physical instrument, enter its hostname or IP address and port in Settings; the usual SCPI
port is 5025. Settings save the instrument address locally. Demo mode does not connect to an instrument.
Tests and CI do not use physical hardware.

## Source layout

| Path | Contents |
| --- | --- |
| `cmd/multimetermirror/` | User interface and application startup |
| `internal/display/` | Polling, formatting, VFD rendering, range, and image capture |
| `internal/meter/` | SCPI transport and Bonjour instrument discovery |
| `internal/i18n/` | Device-language selection and German translations of English source strings |
| `resources/localizations/` | Localized Apple permission descriptions |
| `MultimeterMirror.xcodeproj/` | Shared Xcode project for iPhone/iPad |
| `iOS/` | App property list and local signing configuration |
| `scripts/version.py` | Check and update shared version fields and check app-ID consistency |
| `.github/workflows/check.yml` | Offline tests, macOS build, and unsigned iOS build |

## Known limitations

Not every user-selected secondary function can be identified automatically. The third MEAS row
supports local calculations from received readings, not an arbitrary third channel. Assigning
a unit manually cannot supply a missing measurement.
Do not infer units from numeric values. The iOS layout needs dedicated adjustments while preserving
the accepted macOS layout. Proven SCPI mappings and limitations are documented in [docs/SCPI.md](docs/SCPI.md).

## Manual readout layouts

In Settings, choose **Auto**, **Man 1** (primary), **Man 2** (primary + secondary), or **Man 3**
(primary + secondary + MEAS). The current mode is shown in the header and the choice is saved locally.
Return to Auto at any time. These options change only the application, not the instrument settings.
The secondary unit still uses the explicit `?` selector, even before a reading is available.

For Man 3, select the MEAS source, then open the **MEAS** section in Settings or tap the third row. Calculation parameters are saved locally. Enter references, offsets and limits in base units (e.g. `0.01 V`, not `10 mV`). Power requires primary DC voltage and explicitly assigned secondary DC current, or the reverse. To configure that signal, tap the secondary unit and choose **DC**. The app does not guess AC/DC from a unit such as A alone. Statistics collects primary samples only while selected in Man 3 and starts from zero each time it is selected again; it does not depend on the instrument's statistics setting. Logging starts only through its explicit start button. Prerequisites and formulas for every source are documented in [docs/SCPI.md](docs/SCPI.md).

A missing or incompatible input appears as a dash with an explanation. The application does not send `MEAS?` or invent a `FETC3?` command.

Manual secondary reads use the primary connection. Local MEAS calculations add no instrument queries. If an optional response times out,
the stream is discarded, reconnected, and that query is backed off for ten seconds. The primary
sample remains displayed, and polling resumes. There can be a short pause while detecting the timeout.
A valid numeric secondary reply is not proof that the instrument is actively refreshing that function;
SCPI does not provide a reliable activity flag for every secondary configuration.

## Collaboration and versioning

Before starting work with a clean working tree, run `git pull --ff-only`. Review changes with
`git diff`, commit related changes together, and upload them with `git push`. App packages and
source ZIP files are not used for version control.

```bash
git status
git diff
go test ./...
python3 scripts/version.py --check
```

Set a new version consistently across all required files:

```bash
python3 scripts/version.py 0.3.30 --build 33
```

This updates `VERSION`, the visible app version, Fyne metadata, and the app property lists together.
Commit the version fields together and create release tags for tested releases.
Use `mcedit` for manual text editing.

## License

**MIT**, see [LICENSE](LICENSE).
The Go font is covered by [GO-FONT-LICENSE.txt](GO-FONT-LICENSE.txt).
Dependencies and pinned module versions are listed in `go.mod` and `go.sum`.

## iOS background connection

Settings includes **Disconnect when app enters background**, disabled by default. Enable it to close the SCPI connection when switching apps; otherwise the app leaves the connection open. The preference is saved; returning to the foreground does not deliberately reconnect an untouched connection. iOS can still suspend execution, so uninterrupted background polling is not guaranteed. Quitting the application continues to close all connections regardless of this preference.

## Settings

The settings overlay fills the usable screen area, respecting the iPhone notch, rounded corners and home indicator. On iOS, Display, MEAS, Connection, and Demo have large, directly visible icon tiles: a 2×2 grid above the content in portrait, and a column on the left in landscape. No main section is hidden in an overflow menu. The bottom buttons have 52-point touch targets. Desktop builds keep top tabs. Form labels wrap above their inputs, content scrolls vertically, and OK / Cancel / Reset stay visible at the bottom, including on small iPhones in portrait and landscape. The MEAS tab is enabled only for Man 3; its parameters are edited directly in that section. **OK** applies and saves the draft; **Cancel** (or Escape) discards it. **Reset** loads default values into the draft and requires OK to apply them.

Connect and Disconnect are immediate actions in the Connection section and leave settings open. They do not save an edited address; OK saves it for the next launch. Cancel does not undo an explicit connection action. Demo starts immediately too. Statistics reset and CSV start/stop requests are performed on OK.

## Range-based number formatting

Enable **Format readings using instrument range** in Settings → Display and confirm with OK. This preference is enabled by default and persists across launches; an explicitly saved off setting remains off. The primary unit prefix follows the queried range (mV/V, mA/A, Ω/kΩ/MΩ, etc.), for manual and automatic ranging alike. Voltage, current and resistance decimal places follow the range and Slow/Medium/Fast rate. For capacitance the prefix follows its range, while the established numeric precision is retained.

For the secondary reading, range formatting requires an explicitly assigned, supported voltage/current combination including AC/DC. When available, its queried range determines the prefix, overriding the manual prefix only while this option is enabled. Unknown secondary functions, frequency, level readings and missing range replies keep their existing formatting. No range is inferred from the numeric value. Raw received values remain unchanged for local calculations and CSV logging. Range metadata is polled at most twice per second; ADC rate every two seconds.

Configuration booleans use switches on every platform. They edit drafts and persist only on OK.

## iOS orientations

Rotate freely between landscape and upright portrait. In portrait, larger cards use the available height and remain centered vertically. Each card shows its measurement name and unit in a header above a full-width value. Unknown secondary units keep a touchable question-mark control in the header. Statistics uses a two-column, three-row grid, and the optional range bar stays below the primary card. On iOS, landscape shows the live status and version in the center of the header, leaving more vertical space for readings. Portrait keeps the status at the bottom. The title and controls remain at the top. Visible row count still follows Auto / Man 1 / Man 2 / Man 3; portrait does not create additional measurement channels. Settings continue to fill the screen. The desktop layout is unchanged.

## Live updates and settings responsiveness

The UI keeps at most one pending measurement-update callback and displays its latest sample, rather than replaying obsolete frames. Opening Settings freezes rendering of the covered dashboard while measurement polling, local calculations and logging continue. Connection status still updates in Settings; closing it shows the newest reading immediately. Ordinary value changes refresh affected readouts without refreshing the entire dashboard or rebuilding its row layout.

The local `BenchmarkSettingsLiveUpdates` benchmark measures dashboard-update processing while Settings is open. It excludes native GPU rendering and simulator/device performance; use it for code-level regression checks rather than hardware speed claims.

## Simple font option

Settings → Display includes **Use simple font instead of dot matrix**. It switches all measurement values, including the statistics grid, to solid monospace text using Fyne's normal text renderer. Colors, layouts, raw measurement polling and local calculations are unchanged. Sign space is reserved to keep changing readings steady. The choice is applied and saved with OK; Cancel discards it and Reset restores the default dot matrix.

Simple mode skips dot-matrix generation. The actual CPU and battery difference depends on device and rendering backend; compare both modes on the same iPhone and measurement configuration. `BenchmarkMeasurementRendering` measures local software canvas captures and is not an iPhone CPU benchmark.
