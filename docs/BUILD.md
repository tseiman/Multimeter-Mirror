# Building Multimeter Mirror

Run all commands from the repository root. Go and dependency versions are recorded in `go.mod`
and `go.sum`; the project currently uses Go 1.25. Fyne uses CGO, so native builds also require a
matching C compiler. Changing `GOOS` alone is not enough to cross-compile this application.

## Shared checks

```bash
go version
go mod download
python3 scripts/version.py --check
go test ./...
go test -race ./internal/...
```

On Windows, the Python command may be `python` rather than `python3`.
Tests do not require a physical instrument and do not change instrument configuration.

## macOS

Requirements: Go, Python 3 for version tooling, and Xcode Command Line Tools.
Building for iOS additionally requires the full Xcode installation.

```bash
xcode-select --install
bash build-mac.sh
open "dist/Multimeter Mirror.app"
```

The result is `dist/Multimeter Mirror.app`, native to the build Mac's architecture. The script
bundles the icon, license texts, and localized Apple permission descriptions, then applies a local
ad-hoc signature. It does not produce a universal Intel/Apple Silicon app or a Developer ID signature.
Public download distribution needs a separate Developer ID signing and Apple notarization step.
Certificates and credentials must not be committed.

## iOS / iPadOS with Xcode

Requirements: macOS, full Xcode with an iOS SDK compatible with the device, Go, and Python 3.
The Xcode build script searches for Go in PATH, falling back to `/usr/local/go/bin/go`.
When using Homebrew Go, make its installation directory available to Xcode.
The current deployment target is iOS 15 or newer. The app runs in landscape orientation only.

Since 0.3.6, the project is `MultimeterMirror.xcodeproj`, its scheme and target are
`MultimeterMirror`, and its display name is “Multimeter Mirror”.

### App identity since 0.3.7

The bundle ID and Fyne app ID are **`de.mdnetwork.ts.multimetermirror`**:
`de.mdnetwork` is the reversed domain with its hyphen removed, `ts` is the personal namespace,
and `multimetermirror` identifies the application. Apple also permits hyphens; the selected form
matches familiar Java package notation. This is an identifier, not a URL or a required DNS lookup.

The previous ID, `local.hmc8012.live`, is no longer used for startup or signing. This change means:

- iOS treats it as a separate installation with a separate data container. Both versions may appear
  on the device with the same display name.
- Host/port, range visibility, and other local preferences start fresh under the new Fyne ID.
  There is no automatic data migration.
- The old application and its saved files remain available. Export any needed display captures
  from its Documents folder before deleting it later.
- Xcode must register the new app ID and create its provisioning profile. Keep the existing team
  and automatic signing selected under Signing & Capabilities; the local team ID is unchanged.
- The app-ID change alone does not require a new development certificate or keychain authorization.
  Xcode can reuse the existing development certificate.

The capture subfolder remains `HMC8012 Screenshots`, as do the existing filename patterns, because
they identify the currently supported instrument.

### Device setup

1. Open `MultimeterMirror.xcodeproj` from **this checkout**.
2. If necessary, create the local signing configuration:

```bash
cp iOS/Signing.local.xcconfig.example iOS/Signing.local.xcconfig
mcedit iOS/Signing.local.xcconfig
```

Set `HMC_DEVELOPMENT_TEAM` to the team ID from your Xcode account. The migrated local checkout
already contains the previously working team ID. `.gitignore` keeps this file local. The shared
project reads it through `iOS/Signing.xcconfig`; personal team settings do not need to be written
into `project.pbxproj`.

3. Enable automatic signing under the target's Signing & Capabilities settings.
4. Connect and unlock the iPhone, trust the Mac, and enable Developer Mode on the device.
5. Select the iPhone as the run destination and press Run. Allow local network access when prompted.

A free Personal Team is sufficient for personal device tests, subject to Apple's expiring development
profiles. The private signing key stays in the keychain. TestFlight and App Store distribution require
an appropriate Apple membership and a separate release process. Disabling Developer Mode prevents
the development-signed app installed through Xcode from running.

The Python build phase compiles the Go/Fyne executable; Xcode then bundles and signs the app.
The scene configuration in `iOS/Info.plist` is needed for the working window startup path.
During an Xcode build, `build_ios.py` also copies the localized Apple permission descriptions into
the app bundle. Keep `resources/localizations/` in the checkout.

### Compile an unsigned iOS binary

```bash
python3 build_ios.py --output dist/MultimeterMirror-ios
python3 build_ios.py --simulator --output dist/MultimeterMirror-simulator
```

The first command produces an arm64 device binary; the second produces a simulator binary for the
build Mac's architecture. These are individual executables, not installable IPA files or complete
simulator app bundles. Use Xcode for installation and launch.

## Windows (native development; not yet tested on Windows)

Requirements: Go for Windows, Git, and a compatible 64-bit GCC/MinGW toolchain in PATH. Fyne suggests
MSYS2 as one option. Go and the compiler must target the same architecture. Check the tools first:

```powershell
go version
gcc --version
```

Then use PowerShell in the repository:

```powershell
go test ./...
./build-windows.ps1
./dist/Multimeter-Mirror.exe
```

If the local PowerShell execution policy blocks the script, perform the same build directly without
changing the system-wide execution policy:

```powershell
New-Item -ItemType Directory -Force -Path dist
go build -trimpath -ldflags='-s -w -H=windowsgui' -o dist/Multimeter-Mirror.exe ./cmd/multimetermirror
Copy-Item LICENSE, GO-FONT-LICENSE.txt -Destination dist
```

The result is a native `dist/Multimeter-Mirror.exe` with license texts. The script does not yet create
an installer, a Windows code signature, or embedded Windows icon resources. For console diagnostics,
use `go run ./cmd/multimetermirror --demo` instead. Bonjour discovery uses local-network multicast;
Windows Firewall may require permission.

## Linux (native development; not yet tested on Linux)

Requirements: the Go version from `go.mod`, GCC, and graphics development libraries. On Debian/Ubuntu,
install the native dependencies with:

```bash
sudo apt-get update
sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
bash build-linux.sh
./dist/Multimeter-Mirror --demo
```

Install Go separately if the distribution package is too old. The app requires a graphical session
and working OpenGL drivers. The result is a native `dist/Multimeter-Mirror` binary with license texts,
not a DEB, RPM, or AppImage package. Run `go test ./...` in the normal Linux development environment.

## Interface language

The app reads the device's preferred language at startup: German (`de`, including regional variants)
or English. Unsupported languages fall back to English. Restart after changing the device language.
Buttons, settings, measurement labels, connection status, and application-defined errors are translated.
Instrument identity strings, physical units, SCPI commands, filenames, and operating-system error
details are not translated. English source strings and German translations live in `internal/i18n/`.
Apple permission descriptions are provided in `resources/localizations/{en,de}.lproj/InfoPlist.strings`.
App property lists declare both supported languages and English as the development language.

## GitHub Actions

`check.yml` runs on a macOS runner for pushes, pull requests, and manual dispatch. It checks version
consistency, runs offline and race tests, builds the macOS app, and compiles an unsigned iOS arm64
binary. It does not access a multimeter or personal Apple signing certificates, and does not publish
releases. Windows/Linux runners and signed release packages remain future work. The actual GitHub
workflow can only be verified after it has been pushed and run.

## Verification limits

`python3 scripts/version.py --check` detects differing version fields and app IDs across code and
packaging. The macOS and iOS commands have been checked locally. Successful compilation does not
replace a physical iPhone test. Windows and Linux remain documented build paths, not claimed platform
test results.

## Official references

- [Fyne: platform prerequisites](https://docs.fyne.io/started/quick/)
- [Fyne: desktop packaging](https://docs.fyne.io/started/packaging/)
- [Fyne: cross-compiling](https://docs.fyne.io/started/cross-compiling/)
- [Apple: bundle ID syntax](https://developer.apple.com/documentation/BundleResources/Information-Property-List/CFBundleIdentifier)
- [Apple: app IDs and provisioning](https://developer.apple.com/help/account/identifiers/register-an-app-id)
- [Apple: Developer Mode](https://developer.apple.com/documentation/xcode/enabling-developer-mode-on-a-device/)
