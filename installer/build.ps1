# 建置單檔安裝程式：.\build.ps1  → ..\..\bopomofo-mixed-english-setup.exe
$ErrorActionPreference = 'Stop'
$here = $PSScriptRoot
$src = Split-Path $here
$p = Join-Path $here 'payload'
Remove-Item $p -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force (Join-Path $p 'lua') | Out-Null
Copy-Item (Join-Path $src 'bopomofo_mixed.schema.yaml'), (Join-Path $src 'english_words.txt'), (Join-Path $src 'english_rank.txt'),
    (Join-Path $src 'install.ps1'), (Join-Path $src 'mixed_english_learned.txt'),
    (Join-Path $src 'symkbd\symkbd.exe'), (Join-Path $src 'symkbd\symkbd.txt') $p
Copy-Item (Join-Path $src 'lua\*.lua') (Join-Path $p 'lua')
$out = Join-Path (Split-Path $src) 'bopomofo-mixed-english-setup.exe'
Push-Location $here
try { go build -trimpath -ldflags '-s -w' -o $out . } finally { Pop-Location }
Remove-Item $p -Recurse -Force
Write-Host "已建置：$out ($((Get-Item $out).Length) bytes)"
