$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force -Path dist | Out-Null
go build -trimpath -ldflags='-s -w -H=windowsgui' -o dist/Multimeter-Mirror.exe ./cmd/multimetermirror
if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }
Copy-Item LICENSE, GO-FONT-LICENSE.txt -Destination dist
