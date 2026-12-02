# Multimeter-Mirror

A fast desktop and mobile readout for a multimeter at your workbench. The current implementation
supports the **Rohde & Schwarz/HAMEG HMC8012** over LAN/SCPI. Other instruments are not implemented yet.
The application is named **Multimeter Mirror**. Since 0.3.7, its application ID is
`de.mdnetwork.ts.multimetermirror`, using reverse-DNS notation without hyphens.
That ID introduced a separate application identity, with fresh connection and range preferences
and a separate iOS data container. See [docs/BUILD.md](docs/BUILD.md) for signing details.

The primary target is **iOS in landscape orientation**, sharing a Go/Fyne codebase with the desktop app.
The interface uses **German or English according to the device language**, with English as the fallback.
Restart the app after changing the language. Documentation and code comments are always written in
English unless explicitly requested otherwise.

## Version and platforms

Current version: **0.3.8 / Build 11**. The version file is [`VERSION`](VERSION).

| Platform | Status | Build |
| --- | --- | --- |
| iOS / iPadOS | Started on a physical iPhone; layout and more measurement combinations still need work | Xcode project or `python3 build_ios.py` |
| macOS | Working desktop app; preserve its accepted layout | `bash build-mac.sh` |
| Windows | Intended source compatibility; not tested on Windows yet | `./build-windows.ps1` in PowerShell with Go and GCC |
| Linux | Intended source compatibility; not tested on Linux yet | `bash build-linux.sh` with Go, GCC, and graphics headers |

See [docs/BUILD.md](docs/BUILD.md) for prerequisites, commands, and signing instructions.
**Use this Git checkout and its Xcode project for development.** Previous source ZIP folders are no
longer the current development source.

## Features

- Up to three readings in a dense, square VFD matrix font.
- Optional range bar directly below the primary reading.
- Explicit secondary-unit selection through `?`; the label changes from unknown to the selected
  measurement, such as frequency or current.
- Connect to the saved instrument at startup; stop after three failures and wait for manual interaction.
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
port is 5025. A previous instrument hostname remains as the first-run default in the code.
Settings can save any HMC8012 address locally. Demo mode does not connect to an instrument.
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

Not every user-selected secondary function is retrieved reliably, and the third “Meas” reading
is not generally supported yet. Assigning a unit manually cannot supply a missing measurement.
Do not infer units from numeric values. The iOS layout needs dedicated adjustments while preserving
the accepted macOS layout. Proven SCPI mappings and limitations are documented in [docs/SCPI.md](docs/SCPI.md).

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
python3 scripts/version.py 0.3.9 --build 12
```

This updates `VERSION`, the visible app version, Fyne metadata, and the app property lists together.
Commit the version fields together. Create release tags only for tested releases; do not reconstruct
an invented Git history from old source ZIP files. Use `mcedit` for manual text editing.

## License

**MIT**, see [LICENSE](LICENSE). The repository's existing license is retained.
The Go font is covered by [GO-FONT-LICENSE.txt](GO-FONT-LICENSE.txt).
Dependencies and pinned module versions are listed in `go.mod` and `go.sum`.
