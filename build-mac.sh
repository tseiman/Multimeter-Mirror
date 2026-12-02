#!/bin/bash
set -eu
cd "$(dirname "$0")"
mkdir -p "dist/HMC8012 Live.app/Contents/MacOS" "dist/HMC8012 Live.app/Contents/Resources"
go build -trimpath -ldflags="-s -w" -o "dist/HMC8012 Live.app/Contents/MacOS/HMC8012Live" ./cmd/hmcdisplay
cp Info.plist "dist/HMC8012 Live.app/Contents/Info.plist"
cp Icon.icns "dist/HMC8012 Live.app/Contents/Resources/AppIcon.icns"
cp LICENSE GO-FONT-LICENSE.txt "dist/HMC8012 Live.app/Contents/Resources/"
codesign --force --sign - "dist/HMC8012 Live.app"
du -sh "dist/HMC8012 Live.app"
