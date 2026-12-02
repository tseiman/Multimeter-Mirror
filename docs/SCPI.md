# Nachgewiesene SCPI-Zuordnung und offene Punkte

Grundlage: HAMEG HMC8012, Firmware 01.400; die bereits vorhandenen Offline-Tests
enthalten Antwortbeispiele. Änderungen an dieser Zuordnung brauchen echte Evidenz,
keine Vermutung aus Messwertgrößen oder Screenshot-OCR.

## AC-Spannung plus Frequenz

Am 02.12.2026 übernommen aus der Entwicklung vom 01.12.2026:

| Abfrage | Beispielantwort |
| --- | --- |
| `SENS:FUNC?` | `"FREQ"` |
| `CONF?` | `"FREQ:VOLT,7.0000000E+05"` |
| `FETC?` | `1.88462257E-01` |
| `FETC2?` | `5.01789337E+02` |

Das gleichzeitig sichtbare Gerätedisplay zeigte AC-Spannung als Main und Frequenz als 2nd.
`FETC?` entspricht somit hier ca. 188 mV AC; `FETC2?` entspricht ca. 502 Hz.
In genau dieser nachgewiesenen Kombination werden beide Antworten auf der bestehenden
Hauptverbindung gelesen. Die Einheit des Zweitwerts bleibt nach Benutzerwunsch manuell.
Die Kombination ist kein Beweis für identisches Verhalten anderer Messfunktionen.

## Weitere Fälle

Die bisherige optionale Zweitwert-Abfrage auf einer separaten Verbindung ist noch nicht
für alle Kombinationen zuverlässig. Ein ausbleibender Zweitwert beweist nicht, dass
keine Zweitfunktion eingestellt ist. `CALC:POW?` deckt die bekannte Leistungsberechnung ab;
ein beliebiger dritter „Meas“-Wert wird noch nicht allgemein unterstützt.

Screenshots werden ausschließlich auf expliziten Knopfdruck mit `HCOP:DATA?` über die
Hauptverbindung geholt; der Messwertabruf wartet während der vollständigen Binärantwort.
Eine unvollständige Bildantwort führt zum Schließen des Datenstroms, damit Bildbytes
nicht als Messwerte interpretiert werden.

Die strikte Abfrage-Allowlist liegt in `internal/meter/client.go`. Keine Setzer,
kein `READ?`, `MEAS?`, Triggern, Reset, Speichern oder Abrufen von Konfigurationen.
CI und gewöhnliche Tests verwenden ausschließlich lokale Testverbindungen.
