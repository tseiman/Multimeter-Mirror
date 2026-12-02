# Project rules

- Read README.md before making changes. Use this Git checkout as the sole current source.
- Write README files, documentation, code comments, docstrings, and commit messages in English unless explicitly requested otherwise.
- User-facing text supports German and English according to the device language. Keep translations in the localization resources; use English source strings in code.
- Use mcedit for manual text editing, never nano unless explicitly requested.
- Write each shell command on one complete line, without backslash continuations.
- Do not use computer control or access the physical instrument without an explicit request.
- In particular, do not switch measurement functions, exercise relays, or write persistent instrument configuration.
- Do not guess secondary or third measurement meanings. Keep manual assignment separate from SCPI retrieval.
- Improve the iOS layout separately; preserve the accepted macOS layout.
- Do not commit local signing settings, certificates, private keys, build outputs, or user data.
- Run offline tests with go test ./... and check versions with python3 scripts/version.py --check.
- Update all version fields together using scripts/version.py. Do not distribute source ZIP files as development snapshots.
