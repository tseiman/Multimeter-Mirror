# Proven SCPI mappings and remaining questions

Evidence comes from a HAMEG HMC8012 running firmware 01.400; the offline tests include example
responses. Changes to these mappings require evidence, not guesses based on numeric magnitudes
or screenshot OCR.

## AC voltage with frequency

Imported on December 2, 2026 from the development observations recorded on December 1, 2026:

| Query | Example response |
| --- | --- |
| `SENS:FUNC?` | `"FREQ"` |
| `CONF?` | `"FREQ:VOLT,7.0000000E+05"` |
| `FETC?` | `1.88462257E-01` |
| `FETC2?` | `5.01789337E+02` |

The instrument display simultaneously showed AC voltage as Main and frequency as 2nd.
In this combination, `FETC?` therefore corresponds to approximately 188 mV AC, while `FETC2?`
corresponds to approximately 502 Hz. Both responses are read over the existing primary connection.
The secondary unit remains explicitly assigned by the user. This observation does not establish
identical behavior for other measurement combinations.

## Front-panel power can be unavailable through SCPI

A read-only check on December 2, 2026, with firmware 01.400 and front-panel power enabled,
returned the following responses:

| Query | Response |
| --- | --- |
| `SENS:FUNC?` | `"VOLT"` |
| `CALC:FUNC?` | `NULL` |
| `CALC:STAT?` | `0` |
| `FETC?` | `4.51907841E-03` |
| `FETC2?` | `2.75230991E-06` |
| `CALC:POW?` | `-1` |

The front panel simultaneously showed DC voltage, DC current, and a rounded power reading.
The instrument nevertheless reported its documented power-unavailable sentinel. The app must not
turn this sentinel into zero or claim that a calculated product is a retrieved instrument reading.
This observation establishes a mismatch between front-panel display and SCPI availability; it does
not establish its firmware-level cause. No settings were changed during the check.

## Manual readout queries

Manual layouts use `FETC?` for the primary reading. Man 1 omits secondary and math queries.
Man 2/3 request `FETC2?` on the same connection. No `FETC3?` is assumed, and `MEAS?` remains
forbidden because it can initiate or configure measurements rather than just retrieve a result.

Man 3 calculates its explicitly selected MEAS source locally from received readings; it does not query device math results.

Power requires a DC voltage/current pair with the secondary unit and DC signal explicitly assigned. It uses `U × I` (with optional wire loss `I²R` in the calculation model). An unspecified AC/DC signal leaves the result unavailable rather than guessing.

Statistics displays Min, Max, Mean, Count, sample standard deviation (`n−1`), and peak-to-peak together. It accumulates valid primary samples only while Statistics is selected in Man 3, excluding invalid/overrange readings. Leaving this mode stops collection; selecting it again starts a fresh session. Statistics starts fresh when the primary function changes or the session restarts. These samples and their time span can differ from the instrument's internal statistics; repeated polls are counted as received samples. No instrument statistics or settings are reset.

### Local MEAS prerequisites

Select **Man 3**, then choose the MEAS source in Settings. Edit parameters directly in the **MEAS** section (also opened by tapping the third row), then confirm with **OK**. Parameters persist between launches and use base units, not the displayed engineering prefix; e.g. enter `0.01 V` as `0.01`, not `10` for 10 mV.

| Source | Inputs and parameters | Unavailable result |
| --- | --- | --- |
| Power | DC voltage and DC current, in either primary/secondary order; explicitly assign DC to the secondary unit. Optional wire resistance, default 0 Ω. | Missing second reading, unspecified signal, AC pair, or incompatible units. |
| Statistics | Valid primary samples; optional count limit (0 unlimited, maximum 50000). Reset affects app statistics only. | Individual cells show a dash before enough valid samples; sample deviation needs two. |
| AC+DC RMS | Matching V/V or A/A components; primary DC + secondary explicitly AC, or primary AC + secondary explicitly DC. Uses `hypot(AC, DC)`. | Missing component, incompatible unit/signal, or negative AC magnitude. |
| dB | Voltage/current and positive reference in the same explicitly selected base unit; `20 log10(abs(x)/reference)`. | Missing/mismatched reference unit; zero input is −INF. |
| dBm | Voltage/current and positive reference resistance (default 600 Ω); `10 log10((V²/R)/0.001)` or `10 log10((I²R)/0.001)`. | Unsupported primary unit; zero input is −INF. This is equivalent power for the configured resistance. |
| Offset | Primary value minus local offset in an explicitly selected base unit. | Missing/mismatched parameter unit. |
| Limits | Inclusive lower/upper bounds in an explicitly selected base unit. PASS or red FAIL. | Missing/mismatched parameter unit. |
| Logging | Explicit **Start local CSV log** action, interval ≥ 0.05 s and optional row limit (0 unlimited). Stop reports the saved file path. | Stopped until started; file errors appear as hints. |

CSV files are saved in the application's `Documents/Multimeter Mirror Logs` directory (inside the app container on iOS). Changing the primary function or leaving logging stops recording. Recording never starts automatically after relaunch. Values are received samples, without a guarantee of simultaneous channel acquisition or a distinct instrument conversion for every poll.

Auto retains the optional secondary connection except for the proven AC-voltage/frequency combination.
A missing reply does not prove that no secondary function is configured. Manual rows are stable and
show a dash for missing samples instead of zero or old values. An instrument that returns an old but
valid number without an activity flag cannot be distinguished from an active measurement by row count.

Optional primary-stream reads have a 700 ms timeout. A transport failure discards that stream before
reconnecting; late replies cannot become primary readings. The failed query is skipped for ten seconds,
while primary polling resumes. Explicit layout/source changes clear the cooldown. Malformed complete
responses are omitted and backed off. Measurement metadata is still refreshed every two seconds.
Manual unit assignments survive this internal optional-read reconnect, but are cleared when the
observed measurement signature changes or the user starts a new connection.

Screenshots are requested only after an explicit button press, using `HCOP:DATA?` on the primary
connection. Measurement queries wait until the entire binary response has been read. An incomplete
image response closes the stream so image bytes cannot be mistaken for measurement responses.

The strict query allowlist is in `internal/meter/client.go`. No setters, `READ?`, `MEAS?`, triggers,
resets, configuration saves, or configuration recalls are allowed. CI and normal tests use local
fixture connections only.

## Range-based display formatting

The optional saved range-format preference reads `SENS:ADCR?` and the primary function's `SENS:<function>:RANG?`, even when the range bar is hidden. A secondary range query is made only for an explicitly assigned legal V/A + AC/DC combination, using its function-specific `RANG?`. This retrieves that function's range; it does not identify which secondary function is active. No configuration is written.

Display decimal steps for voltage/current/resistance are taken from the manufacturer's [HMC8012 data sheet, range and reading-rate tables](https://scdn.rohde-schwarz.com/ur/pws/dl_downloads/dl_common_library/dl_brochures_and_datasheets/pdf_1/HAMEG_DB_EN_HMC8012.pdf). Slow uses the listed range precision; Medium/Fast use one fewer decimal place. The special 750 V, 1000 V, 10 A and 250 MΩ ranges have explicit steps. Capacitance uses its queried range prefix without inventing undocumented display resolution. Unavailable metadata keeps the existing numeric format. Optional secondary range timeouts close and reconnect the affected stream using the existing backoff mechanism.
