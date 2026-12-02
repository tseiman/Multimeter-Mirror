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

## Manual readout queries

Manual layouts use `FETC?` for the primary reading. Man 1 omits secondary and math queries.
Man 2/3 request `FETC2?` on the same connection. No `FETC3?` is assumed, and `MEAS?` remains
forbidden because it can initiate or configure measurements rather than just retrieve a result.

Man 3 uses an explicitly selected source:

| Source | Query | Required current calculation | Meaning |
| --- | --- | --- | --- |
| Power | `CALC:POW?` | Active `POW`, DC voltage/current pair | Watts; the documented unavailable sentinel `-1` is omitted |
| Mean | `CALC:AVER:AVER?` | Active `AVER` | Primary measurement units |
| Minimum | `CALC:AVER:MIN?` | Active `AVER` | Primary measurement units |
| Maximum | `CALC:AVER:MAX?` | Active `AVER` | Primary measurement units |
| Sample count | `CALC:AVER:COUN?` | Active `AVER` | Dimensionless integer |

These are query-only commands documented in the manufacturer's
[SCPI programmer's manual, mathematical functions](https://scdn.rohde-schwarz.com/ur/pws/dl_downloads/dl_common_library/dl_manuals/gb_1/previous_45/h/hmc8012_1/HMC8012_SCPI_ProgrammersManual_en_01.pdf).
Statistics are not reset, started, or configured by the application. This single-row selection
is not a reproduction of the instrument's entire statistics panel. Other MEAS functions such as
dB/dBm and limits are not mapped to an arbitrary numeric result.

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
