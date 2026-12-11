# 安裝「注音·中英混打」方案到 Rime 使用者資料夾並重新部署小狼毫
$ErrorActionPreference = 'Stop'
$src = $PSScriptRoot
$rime = Join-Path $env:APPDATA 'Rime'
$utf8 = New-Object Text.UTF8Encoding $false

$root = $null
try { $root = (Get-ItemProperty 'HKLM:\SOFTWARE\Rime\Weasel' -ErrorAction Stop).WeaselRoot } catch {}
if (-not $root) {
    $root = Get-ChildItem "$env:ProgramFiles\Rime", "${env:ProgramFiles(x86)}\Rime" -Directory -Filter 'weasel-*' -ErrorAction SilentlyContinue |
        Sort-Object Name | Select-Object -Last 1 -ExpandProperty FullName
}
if (-not $root) { throw '找不到小狼毫，請先安裝小狼毫（Weasel）。' }

# 1. 複製方案、詞表、lua
New-Item -ItemType Directory -Force (Join-Path $rime 'lua') | Out-Null
Copy-Item (Join-Path $src 'bopomofo_mixed.schema.yaml'), (Join-Path $src 'english_words.txt'), (Join-Path $src 'english_rank.txt') $rime -Force
Copy-Item (Join-Path $src 'lua\*.lua') (Join-Path $rime 'lua') -Force
# 符號鍵盤：先關掉舊的才能覆蓋；符號表已存在就保留使用者改過的版本
Get-Process symkbd -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 300
# 安裝包裡放在最上層；原始碼資料夾裡則在 symkbd\ 子資料夾
$kbdSrc = $src
if (-not (Test-Path (Join-Path $kbdSrc 'symkbd.exe'))) { $kbdSrc = Join-Path $src 'symkbd' }
if (-not (Test-Path (Join-Path $kbdSrc 'symkbd.exe'))) {
    throw '找不到 symkbd.exe。在原始碼資料夾請先到 symkbd 資料夾執行：go build -ldflags "-s -w -H windowsgui" -o symkbd.exe .'
}
Copy-Item (Join-Path $kbdSrc 'symkbd.exe') $rime -Force
$layout = Join-Path $rime 'symkbd.txt'
if (Test-Path $layout) {
    Copy-Item (Join-Path $kbdSrc 'symkbd.txt') (Join-Path $rime 'symkbd.default.txt') -Force
    Write-Host '保留原本的 symkbd.txt（新版預設符號表另存為 symkbd.default.txt）'
} else {
    Copy-Item (Join-Path $kbdSrc 'symkbd.txt') $layout
}
Write-Host "已複製到 $rime"

# 2. 舊版是改寫「注音」方案的 bopomofo.custom.yaml，現在改成獨立方案，把舊的拿掉
$custom = Join-Path $rime 'bopomofo.custom.yaml'
$backup = "$custom.bak"
function Test-Ours($path) { (Test-Path $path) -and (Select-String -Path $path -Pattern 'mixed_english' -Quiet) }
if (Test-Ours $custom) {
    Remove-Item $custom
    Write-Host '已移除舊版的 bopomofo.custom.yaml（原本的「注音」方案恢復原狀）'
    if ((Test-Path $backup) -and -not (Test-Ours $backup)) {
        Move-Item $backup $custom
        Write-Host '已還原安裝前的 bopomofo.custom.yaml'
    }
}
if (Test-Ours $backup) { Remove-Item $backup }

# 3. 一併帶上學習紀錄（選過英文的輸入），和這台電腦原有的紀錄合併
$learnedSrc = Join-Path $src 'mixed_english_learned.txt'
$learnedDst = Join-Path $rime 'mixed_english_learned.txt'
if (Test-Path $learnedSrc) {
    $lines = @(Get-Content $learnedSrc -Encoding UTF8)
    if (Test-Path $learnedDst) { $lines += Get-Content $learnedDst -Encoding UTF8 }
    $header = $lines | Where-Object { $_ -like '#*' } | Select-Object -First 1
    $words = $lines | Where-Object { $_ -and $_ -notlike '#*' } | Sort-Object -Unique
    [IO.File]::WriteAllLines($learnedDst, [string[]](@($header) + $words), $utf8)
    Write-Host "已合併學習紀錄：$(@($words).Count) 筆"
}

# 4. 把方案加到方案清單最前面（default.custom.yaml）
$dc = Join-Path $rime 'default.custom.yaml'
$item = '{schema: bopomofo_mixed}'
$lines = [Collections.Generic.List[string]]::new()
if (Test-Path $dc) { $lines.AddRange([IO.File]::ReadAllLines($dc, $utf8)) }
if (-not ($lines | Where-Object { $_ -match 'bopomofo_mixed' })) {
    $i = 0..($lines.Count) | Where-Object { $_ -lt $lines.Count -and $lines[$_] -match '^(\s*)schema_list:\s*$' } | Select-Object -First 1
    if ($null -ne $i) {
        $indent = ([regex]::Match($lines[$i], '^\s*').Value) + '  '
        if ($i + 1 -lt $lines.Count -and $lines[$i + 1] -match '^(\s*)-') { $indent = $Matches[1] }
        $lines.Insert($i + 1, "$indent- $item")
    } elseif ($lines | Where-Object { $_ -match 'schema_list' }) {
        Write-Warning "default.custom.yaml 的 schema_list 格式看不懂，請自己加上 - $item，或在小狼毫「輸入法設定」裡勾選「注音·中英混打」。"
    } else {
        # 沒有自訂清單：沿用小狼毫預設清單，再把新方案放最前面
        $defaults = @()
        $inList = $false
        foreach ($l in [IO.File]::ReadAllLines((Join-Path $root 'data\default.yaml'), $utf8)) {
            if ($l -match '^schema_list:') { $inList = $true; continue }
            if ($inList) {
                if ($l -match '^\s*-\s*(?:\{\s*)?schema:\s*([\w]+)') { $defaults += $Matches[1] }
                elseif ($l -match '^\S') { break }
            }
        }
        $p = 0..($lines.Count) | Where-Object { $_ -lt $lines.Count -and $lines[$_] -match '^patch:\s*$' } | Select-Object -First 1
        if ($null -eq $p) { $lines.Add('patch:'); $p = $lines.Count - 1 }
        $add = @('  schema_list:', "    - $item") + ($defaults | ForEach-Object { "    - {schema: $_}" })
        $lines.InsertRange($p + 1, [string[]]$add)
    }
    [IO.File]::WriteAllLines($dc, $lines.ToArray(), $utf8)
    Write-Host '已把「注音·中英混打」加到方案清單'
}

# 5. 符號鍵盤開機自動執行，並立刻啟動
$kbd = Join-Path $rime 'symkbd.exe'
Set-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name 'BopomofoMixedSymkbd' -Value "`"$kbd`""
Start-Process $kbd
Write-Host '已啟動符號鍵盤（登入時自動執行）'

# 6. 重新部署，並確認新方案真的有編譯
$deployer = Join-Path $root 'WeaselDeployer.exe'
Write-Host "重新部署：$deployer"
if (Get-Process WeaselDeployer -ErrorAction SilentlyContinue) {
    Write-Warning '小狼毫的設定視窗還開著，部署可能不會執行。請關掉它，或重新開機後再執行一次。'
}
$schemaSrc = Get-Item (Join-Path $rime 'bopomofo_mixed.schema.yaml')
Start-Process $deployer -ArgumentList '/deploy' -Wait
# 實際編譯是小狼毫服務在部署程式結束後才在背景做的，最多等 60 秒
$built = Join-Path $rime 'build\bopomofo_mixed.schema.yaml'
$prism = Join-Path $rime 'build\bopomofo_mixed.prism.bin'
$stamp = [DateTimeOffset]::new($schemaSrc.LastWriteTimeUtc).ToUnixTimeSeconds()
function Test-Built {
    (Test-Path $prism) -and (Test-Path $built) -and
        (Select-String -Path $built -Pattern "bopomofo_mixed.schema: $stamp" -SimpleMatch -Quiet)
}
Write-Host '等待小狼毫編譯新方案…'
for ($i = 0; $i -lt 20 -and -not (Test-Built); $i++) { Start-Sleep -Seconds 1 }
if (-not (Test-Built)) {
    # 部署程式有時不會觸發編譯；重新啟動小狼毫服務，它啟動時一定會檢查並編譯
    Write-Host '重新啟動小狼毫服務…'
    $server = Join-Path $root 'WeaselServer.exe'
    Start-Process $server -ArgumentList '/q' -Wait
    Start-Sleep -Seconds 1
    Start-Process $server -WorkingDirectory $root
    for ($i = 0; $i -lt 60 -and -not (Test-Built); $i++) { Start-Sleep -Seconds 1 }
}
if (-not (Test-Built)) {
    Write-Warning '部署似乎沒有編譯新方案。請在工作列的小狼毫圖示按右鍵選「重新部署」；還是不行就重新開機後再執行一次 install.bat。'
} else {
    Write-Host '完成。按 Ctrl+` 或 F4 選「注音·中英混打」。'
}
