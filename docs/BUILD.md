# Build-Anleitung

Alle Befehle werden aus dem Repository-Hauptverzeichnis ausgeführt. Go-Version und
Modulabhängigkeiten sind in `go.mod` und `go.sum` festgehalten. Momentan wird Go 1.25 verwendet.
Fyne benutzt CGO: Für native Builds wird zusätzlich ein passender C-Compiler benötigt.
Eine reine Änderung von `GOOS` reicht für plattformübergreifende Builds nicht aus.

## Gemeinsame Prüfung

```bash
go version
go mod download
python3 scripts/version.py --check
go test ./...
go test -race ./internal/...
```

Unter Windows heißt Python gegebenenfalls `python` statt `python3`.
Die Tests benötigen kein Messgerät und ändern keine Gerätekonfiguration.

## macOS

Voraussetzungen: Go, Python 3 für Versionswerkzeuge und Xcode Command Line Tools.
Für iOS zusätzlich die vollständige Xcode-Installation.

```bash
xcode-select --install
bash build-mac.sh
open "dist/Multimeter Mirror.app"
```

Ergebnis: `dist/Multimeter Mirror.app`, nativ für die Architektur des verwendeten Macs.
Das Skript bündelt Icon und Lizenztexte und erzeugt eine lokale Ad-hoc-Signatur.
Es erzeugt noch keine universelle Intel/Apple-Silicon-App und keine Developer-ID-Signatur.
Für eine reguläre Download-Veröffentlichung sind Developer-ID-Signierung und Apple-Notarisierung
als eigener Release-Schritt vorgesehen. Zertifikate und Zugangsdaten gehören nicht ins Git.

## iOS / iPadOS mit Xcode

Voraussetzungen: macOS, vollständiges Xcode mit zum Gerät passendem iOS-SDK, Go und Python 3.
Das Xcode-Buildskript sucht Go im PATH und ersatzweise unter `/usr/local/go/bin/go`.
Bei Homebrew-Go muss dessen Verzeichnis für Xcode erreichbar sein.
Deployment-Ziel ist momentan iOS 15 oder neuer. Die App startet ausschließlich im Querformat.

Seit 0.3.6 heißt das Projekt `MultimeterMirror.xcodeproj`, das Scheme und Target
`MultimeterMirror`, die sichtbare App „Multimeter Mirror“.

### App-Identität ab 0.3.7

Bundle-ID und Fyne-App-ID lauten **`de.mdnetwork.ts.multimetermirror`**:
`de.mdnetwork` ist die umgekehrte, ohne Bindestrich geschriebene Domain,
`ts` der persönliche Namensraum und `multimetermirror` die Anwendung.
Apple erlaubt auch Bindestriche; die gewählte Variante passt zusätzlich zur vertrauten
Java-Paketschreibweise. Es ist eine Kennung, keine URL und keine benötigte DNS-Verbindung.

Die vorherige Kennung `local.hmc8012.live` wird nicht mehr zum Starten oder Signieren verwendet.
Die neue Kennung bedeutet:

- iOS betrachtet die App als separate Installation und legt einen neuen Datenbereich an.
  Beide Varianten können mit gleichem sichtbaren Namen nebeneinander liegen.
- Host/Port, Bereichsanzeige und andere lokale Einstellungen starten unter der neuen
  Fyne-ID neu; es gibt keine automatische Datenmigration.
- Die alte App und ihre gespeicherten Dateien bleiben bestehen. Benötigte Gerätebilder
  aus deren Dokumentordner vor einem späteren Löschen separat sichern.
- Xcode muss die neue App-ID und das zugehörige Provisionierungsprofil registrieren bzw.
  erstellen. Unter Signing & Capabilities bleibt das eigene Team und automatisches Signieren
  ausgewählt. Die lokale Team-ID ist unverändert.
- Ein neues Entwicklungszertifikat oder eine neue Schlüsselbund-Freigabe ist allein wegen
  der App-ID-Änderung nicht erforderlich; Xcode kann das vorhandene Zertifikat nutzen.

Der Screenshot-Unterordner bleibt `HMC8012 Screenshots`, ebenso die bisherigen Dateinamen,
weil sie das unterstützte Messgerät bezeichnen.

1. `MultimeterMirror.xcodeproj` aus **diesem Checkout** öffnen.
2. Falls noch nicht vorhanden, die lokale Signierkonfiguration anlegen:

```bash
cp iOS/Signing.local.xcconfig.example iOS/Signing.local.xcconfig
mcedit iOS/Signing.local.xcconfig
```

Die Team-ID aus dem eigenen Xcode-Account als `HMC_DEVELOPMENT_TEAM` eintragen.
Im migrierten lokalen Checkout ist die bereits funktionierende Team-ID übernommen.
Die Datei bleibt durch `.gitignore` lokal. Das gemeinsame Projekt liest sie über
`iOS/Signing.xcconfig`; persönliche Team-Daten müssen nicht in `project.pbxproj` geändert werden.

3. In Xcode unter Target → Signing & Capabilities automatisches Signieren verwenden.
4. iPhone verbinden und entsperren; dem Mac vertrauen, Entwicklermodus auf dem Gerät einschalten.
5. Das iPhone als Ziel auswählen und Run drücken. Beim ersten LAN-Zugriff lokalen Netzwerkzugriff erlauben.

Ein kostenloses Personal Team genügt für eigene Gerätetests, mit Apples zeitlich begrenzten
Entwicklungsprofilen. Der private Signierschlüssel bleibt im Schlüsselbund. TestFlight und
App-Store-Verteilung benötigen einen eigenen Release-Prozess und passende Apple-Mitgliedschaft.
Nach dem Deaktivieren des Entwicklermodus kann die über Xcode installierte App nicht mehr starten.

Die Python-Buildphase erzeugt den Go/Fyne-Prozess, Xcode bündelt und signiert anschließend.
Die Scene-Konfiguration in `iOS/Info.plist` ist für den funktionierenden Fensterstart vorgesehen.

### iOS-Binary ohne Signierung prüfen

```bash
python3 build_ios.py --output dist/MultimeterMirror-ios
python3 build_ios.py --simulator --output dist/MultimeterMirror-simulator
```

Der erste Befehl erzeugt ein arm64-Geräte-Binary, der zweite ein Binary für den Simulator
in der Architektur des Build-Macs. Das sind einzelne ausführbare Dateien, keine installierbaren
IPA-Dateien und keine vollständigen Simulator-App-Pakete. Für Installation und Start Xcode nutzen.

## Windows (native Entwicklung; noch nicht auf Windows getestet)

Voraussetzungen: Go für Windows, Git sowie eine kompatible 64-Bit-GCC/MinGW-Toolchain im PATH.
Fyne empfiehlt dafür unter anderem MSYS2; Compiler und Go müssen zur gleichen Zielarchitektur passen.
Im Terminal zunächst prüfen:

```powershell
go version
gcc --version
```

Dann in PowerShell im Repository:

```powershell
go test ./...
./build-windows.ps1
./dist/Multimeter-Mirror.exe
```

Falls die lokale PowerShell-Ausführungsrichtlinie das Skript blockiert, lässt sich derselbe
Build direkt ausführen, ohne eine systemweite Richtlinie zu ändern:

```powershell
New-Item -ItemType Directory -Force -Path dist
go build -trimpath -ldflags='-s -w -H=windowsgui' -o dist/Multimeter-Mirror.exe ./cmd/multimetermirror
Copy-Item LICENSE, GO-FONT-LICENSE.txt -Destination dist
```

Ergebnis: native `dist/Multimeter-Mirror.exe` mit Lizenztexten. Das Skript erzeugt noch keinen
Installer, keine Windows-Codesignatur und keine eingebetteten Windows-Iconressourcen.
Zum Debuggen mit Konsole stattdessen `go run ./cmd/multimetermirror --demo` verwenden.
Bonjour-Suche verwendet Multicast im lokalen Netz; die Windows-Firewall kann eine Freigabe erfordern.

## Linux (native Entwicklung; noch nicht auf Linux getestet)

Voraussetzungen: Go gemäß `go.mod`, GCC und Grafik-Entwicklungsbibliotheken. Unter Debian/Ubuntu
lassen sich die nativen Abhängigkeiten beispielsweise so installieren:

```bash
sudo apt-get update
sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
bash build-linux.sh
./dist/Multimeter-Mirror --demo
```

Go separat in der benötigten Version installieren, wenn das Distributionspaket älter ist.
Die App benötigt eine grafische Sitzung und funktionierende OpenGL-Treiber. Ergebnis ist das native
Binary `dist/Multimeter-Mirror` plus Lizenztexte, noch kein DEB/RPM/AppImage.
Für die normale Entwicklungsumgebung auf Linux `go test ./...` ausführen.

## GitHub Actions

`check.yml` läuft bei Push, Pull Request und manuellem Start auf einem macOS-Runner:
Versionskonsistenz, Offline-Tests, Race-Tests, macOS-App und unsigniertes iOS-arm64-Binary.
Der Workflow greift auf kein Multimeter und keine persönlichen Apple-Zertifikate zu.
Er veröffentlicht keine Releases. Windows-/Linux-Runner und signierte Release-Pakete sind noch offen.
Der erste tatsächliche GitHub-Lauf kann erst nach dem Push geprüft werden.

## Version und Grenzen der Prüfung

`python3 scripts/version.py --check` verhindert abweichende Versionsnummern in App und Paketen.
Die Befehle für macOS und iOS sind lokal geprüft. Eine erfolgreiche iOS-Kompilierung ersetzt keinen
Test auf dem physischen iPhone. Windows und Linux sind dokumentierte Build-Wege, keine behaupteten
bereits bestandenen Plattformtests.

## Offizielle Hinweise

- [Fyne: Voraussetzungen je Plattform](https://docs.fyne.io/started/quick/)
- [Fyne: Desktop-Paketierung](https://docs.fyne.io/started/packaging/)
- [Fyne: Cross-Compiling](https://docs.fyne.io/started/cross-compiling/)
- [Apple: Bundle-ID und erlaubte Zeichen](https://developer.apple.com/documentation/BundleResources/Information-Property-List/CFBundleIdentifier)
- [Apple: App-ID und Provisionierung](https://developer.apple.com/help/account/identifiers/register-an-app-id)
- [Apple: Entwicklermodus](https://developer.apple.com/documentation/xcode/enabling-developer-mode-on-a-device/)
