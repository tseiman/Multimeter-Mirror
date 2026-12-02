# Projektregeln

- Vor Änderungen README.md lesen. Nur diesen Git-Checkout als aktuelle Quelle verwenden.
- Manuelle Textbearbeitung mit mcedit, nicht nano.
- Jeden Shellbefehl vollständig in einer Zeile schreiben, keine Backslash-Zeilenfortsetzungen.
- Keine Computersteuerung oder Zugriffe auf das reale Messgerät ohne ausdrücklichen Auftrag.
- Insbesondere keine Messfunktionen umschalten, Relais-Tests oder dauerhaften Konfigurationsschreibvorgänge.
- Zweite und dritte Messgröße nicht raten. Manuelle Zuordnung klar von SCPI-Abruf trennen.
- iOS-Layout separat verbessern; das akzeptierte macOS-Layout beibehalten.
- Lokale Signiereinstellungen, Zertifikate, Schlüssel, Builds und Benutzerdaten nicht committen.
- Tests offline mit go test ./... ausführen; Version mit python3 scripts/version.py --check prüfen.
- Versionsfelder über scripts/version.py gemeinsam ändern. Keine ZIP-Dateien als Quellstand verteilen.
