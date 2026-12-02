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

## Other cases

The optional secondary query on a separate connection is not reliable for every combination.
A missing secondary response does not prove that no secondary function is configured.
`CALC:POW?` covers the known power calculation; an arbitrary third “Meas” reading is not generally
supported yet.

Screenshots are requested only after an explicit button press, using `HCOP:DATA?` on the primary
connection. Measurement queries wait until the entire binary response has been read. An incomplete
image response closes the stream so image bytes cannot be mistaken for measurement responses.

The strict query allowlist is in `internal/meter/client.go`. No setters, `READ?`, `MEAS?`, triggers,
resets, configuration saves, or configuration recalls are allowed. CI and normal tests use local
fixture connections only.
