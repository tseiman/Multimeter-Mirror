#!/bin/bash
set -eu
cd "$(dirname "$0")"
mkdir -p "dist/Multimeter Mirror.app/Contents/MacOS" "dist/Multimeter Mirror.app/Contents/Resources"
go build -trimpath -ldflags="-s -w" -o "dist/Multimeter Mirror.app/Contents/MacOS/MultimeterMirror" ./cmd/multimetermirror
cp Info.plist "dist/Multimeter Mirror.app/Contents/Info.plist"
cp Icon.icns "dist/Multimeter Mirror.app/Contents/Resources/AppIcon.icns"
cp LICENSE GO-FONT-LICENSE.txt "dist/Multimeter Mirror.app/Contents/Resources/"
cp -R resources/localizations/*.lproj "dist/Multimeter Mirror.app/Contents/Resources/"
codesign --force --sign - "dist/Multimeter Mirror.app"
du -sh "dist/Multimeter Mirror.app"
