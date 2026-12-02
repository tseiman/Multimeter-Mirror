# Multimeter-Mirror

Schnelle Messwertanzeige für ein Multimeter am Arbeitsplatz. Die aktuelle Implementierung
unterstützt das **Rohde & Schwarz/HAMEG HMC8012** über LAN/SCPI. Andere Multimeter sind noch
nicht implementiert. Die App heißt **Multimeter Mirror**. Die App-ID ist seit 0.3.7
`de.mdnetwork.ts.multimetermirror` (Reverse-DNS-Schreibweise ohne Bindestriche).
Dies ist eine neue App-Identität: Verbindung und Bereichsanzeige müssen einmal neu eingestellt
werden; iOS legt einen eigenen Datenbereich an. Xcode erstellt das passende Provisionierungsprofil
mit dem vorhandenen Entwicklungszertifikat. Details stehen in [docs/BUILD.md](docs/BUILD.md).

Hauptziel ist **iOS im Querformat**, auf gemeinsamer Go/Fyne-Basis mit der Desktop-App.

## Stand und Plattformen

Aktueller Ausgangsstand: **0.3.7 / Build 10**. Die Versionsdatei ist [`VERSION`](VERSION).

| Plattform | Stand | Build |
| --- | --- | --- |
| iOS / iPadOS | Auf echtem iPhone gestartet; Layout und weitere Messwertkombinationen noch offen | Xcode-Projekt oder `python3 build_ios.py` |
| macOS | Laufende Desktop-App, Layout beibehalten | `bash build-mac.sh` |
| Windows | Quellbasis vorgesehen, noch nicht auf Windows geprüft | `./build-windows.ps1` in PowerShell mit Go und GCC |
| Linux | Quellbasis vorgesehen, noch nicht auf Linux geprüft | `bash build-linux.sh` mit Go, GCC und Grafik-Headern |

Die vollständigen Voraussetzungen, Befehle und Signierhinweise stehen in
[docs/BUILD.md](docs/BUILD.md). **Ab jetzt nur diesen Git-Checkout bearbeiten und dessen
Xcode-Projekt öffnen.** Alte ZIP-Ordner sind keine aktuellen Entwicklungsquellen mehr.

## Funktionen

- Bis zu drei Messwerte in dichter VFD-Matrixschrift.
- Optionaler Bereichsbalken direkt beim Hauptwert.
- Zweite Einheit manuell über `?`; vorher „unbekannt“, danach etwa „Frequenz“ oder „Strom“.
- Gespeicherte Verbindung beim Start versuchen; nach drei Fehlschlägen manuelle Eingabe abwarten.
- Original-Gerätebild auf Knopfdruck lokal als PNG speichern.
- Rein lesende SCPI-Allowlist; keine Messfunktionen umschalten oder Gerätekonfiguration speichern.

## Schnellstart auf dem Mac

Go gemäß `go.mod` und Xcode Command Line Tools vorausgesetzt:

```bash
go test ./...
python3 scripts/version.py --check
go run ./cmd/multimetermirror --demo
bash build-mac.sh
```

Für ein echtes Gerät in den Einstellungen Hostname oder IP und Port angeben; SCPI-Port ist
normalerweise 5025. Es bleibt noch ein bisheriger Gerätehostname als Erststart-Vorgabe im Code;
über die Einstellungen lässt sich jede HMC8012-Adresse dauerhaft lokal speichern.
Die Demo öffnet keine Geräteverbindung. Tests und CI verwenden keine Hardware.

## Aufbau

| Pfad | Inhalt |
| --- | --- |
| `cmd/multimetermirror/` | Oberfläche und Programmstart |
| `internal/display/` | Polling, Formatierung, VFD, Bereich und Bildspeicherung |
| `internal/meter/` | SCPI-Verbindung und Bonjour-Gerätesuche |
| `MultimeterMirror.xcodeproj/` | Gemeinsames Xcode-Projekt für iPhone/iPad |
| `iOS/` | App-Plist und lokale Signierkonfiguration |
| `scripts/version.py` | Versionsfelder prüfen oder gemeinsam aktualisieren |
| `.github/workflows/check.yml` | Offline-Tests sowie macOS- und unsignierter iOS-Build |

## Bekannte offene Punkte

Nicht alle frei gewählten Zweitfunktionen werden zuverlässig abgefragt; der dritte „Meas“-Wert
ist noch nicht allgemein abgebildet. Eine manuelle Einheit ersetzt keinen fehlenden Datenabruf.
Die Einheit darf nicht aus dem Zahlenwert geraten werden. Das iOS-Layout braucht eigene
Anpassungen; das akzeptierte macOS-Layout soll erhalten bleiben.
Nachgewiesene SCPI-Zuordnungen und Grenzen: [docs/SCPI.md](docs/SCPI.md).

## Zusammenarbeit und Versionierung

Vor dem Arbeiten bei sauberem Arbeitsstand `git pull --ff-only` ausführen. Änderungen mit
`git diff` prüfen, zusammenhängend committen und mit `git push` übertragen. Fertige App-Pakete
und Quelltext-ZIPs werden nicht als Versionsverwaltung verwendet.

```bash
git status
git diff
go test ./...
python3 scripts/version.py --check
```

Eine neue Version gemeinsam in allen notwendigen Dateien setzen:

```bash
python3 scripts/version.py 0.3.8 --build 11
```

`VERSION`, sichtbare App-Version, Fyne-Metadaten und App-Plists werden zusammen aktualisiert.
Versionsfelder danach zusammen committen. Release-Tags werden erst für geprüfte Releases
angelegt; die alte ZIP-Historie wird nicht nachträglich als Git-Historie erfunden.
Für manuelle Textbearbeitung ist `mcedit` vorgesehen.

## Lizenz

**MIT**, siehe [LICENSE](LICENSE). Die vorhandene Repository-Lizenz wurde beibehalten.
Die Go-Schrift unterliegt der beiliegenden [GO-FONT-LICENSE.txt](GO-FONT-LICENSE.txt).
Weitere Abhängigkeiten und feste Modulversionen stehen in `go.mod` und `go.sum`.
