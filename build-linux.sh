#!/bin/bash
set -eu
cd "$(dirname "$0")"
mkdir -p dist
go build -trimpath -ldflags="-s -w" -o dist/Multimeter-Mirror ./cmd/multimetermirror
cp LICENSE GO-FONT-LICENSE.txt dist/
