# SwiftInstall 一键安装脚本
# 用法（标准）:
#   irm https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.ps1 | iex
#
# 中国用户加速安装（任选其一）:
#   irm https://cdn.jsdelivr.net/gh/cgartlab/SwiftInstall@main/install.ps1 | iex
#   $env:SIS_MIRROR='ghproxy.com'; irm https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.ps1 | iex
#   irm https://ghproxy.com/https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.ps1 | iex
#
# 跳过 SHA256 校验（只在明确知道自己在做什么时用；默认必须校验）:
#   $env:SIS_SKIP_VERIFY='1'; irm ... | iex
#   powershell -NoProfile -File install.ps1 -SkipVerify

param(
    [switch]$SkipVerify
)

$savedEAP = $ErrorActionPreference
$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$RepoOwner = "cgartlab"
$RepoName = "SwiftInstall"
$InstallDir = "$env:LOCALAPPDATA\SwiftInstall"
$ChecksumAsset = "SHA256SUMS"

# 安装后固定落这三个名字。它们不是随便起的：internal/desktop/sibling_windows.go 的
# siblingName 与 internal/cli/shortcut.go 的 resolveShortcutTarget 都按 sis-desktop.exe
# 找窗口版，图标按 SwiftInstall.ico 找。脚本这边一改名，那边就报"找不到带窗口的程序"。
$CliFileName = "sis.exe"
$DesktopFileName = "sis-desktop.exe"
$IconFileName = "SwiftInstall.ico"

function Write-Info {
    param([string]$Message)
    Write-Host "[SwiftInstall] $Message" -ForegroundColor Cyan
}

function Write-Success {
    param([string]$Message)
    Write-Host "[SwiftInstall] $Message" -ForegroundColor Green
}

function Write-Warn {
    param([string]$Message)
    Write-Host "[SwiftInstall] $Message" -ForegroundColor Yellow
}

function Get-MirrorLabel {
    $mirror = $env:SIS_MIRROR
    if (-not $mirror) { return "" }
    $mirror = $mirror.TrimEnd("/")
    if ($mirror -notmatch "^https?://") { $mirror = "https://$mirror" }
    return $mirror
}

# 所有下载都走同一个前缀逻辑。二进制与 SHA256SUMS 必须走同一条路：镜像能替换文件却替换
# 不掉校验值，校验才有意义；只给二进制加前缀等于让镜像换个源来绕过校验。
function Add-MirrorPrefix {
    param([string]$Url)
    $label = Get-MirrorLabel
    if (-not $label) { return $Url }
    return "$label/$Url"
}

# 从 PROCESSOR_ARCHITECTURE 推发布资产的架构段。资产名用的是 Go 的 GOARCH（amd64/arm64），
# 而 Windows 环境变量是大写（AMD64/ARM64），直接拼会 404。
function Get-TargetArch {
    param([string]$Architecture = $env:PROCESSOR_ARCHITECTURE)
    if (-not $Architecture) {
        throw "无法判断 CPU 架构（PROCESSOR_ARCHITECTURE 为空），请到 Releases 页面手动下载。"
    }
    switch ($Architecture.ToUpperInvariant()) {
        "AMD64" { return "amd64" }
        "X64" { return "amd64" }
        "X86_64" { return "amd64" }
        "ARM64" { return "arm64" }
        "AARCH64" { return "arm64" }
    }
    throw "不支持的 CPU 架构：$Architecture（发布只提供 amd64 与 arm64 的 Windows 构建）。"
}

function Get-LatestRelease {
    $apiUrl = "https://api.github.com/repos/$RepoOwner/$RepoName/releases/latest"
    Write-Info "正在查询最新版本信息..."

    try {
        $release = Invoke-RestMethod -Uri $apiUrl -Headers @{
            "User-Agent" = "SwiftInstall-Installer"
        } -TimeoutSec 30
    } catch {
        throw "无法获取最新版本信息: $_"
    }

    if (-not $release.tag_name) {
        throw "无法解析最新版本信息（tag_name 缺失）。请到 Releases 页面手动下载。"
    }
    Write-Info "最新版本: $($release.tag_name)"
    return $release
}

# 只按完整资产名取，不做正则模糊匹配。
# 为什么：资产名里不含 tag，旧脚本的六层正则全部落空后落到 windows.*amd64\.exe，而
# GitHub 返回资产的顺序里桌面版排在 CLI 前面，于是窗口版被改名成 sis.exe；下一次
# sis update 按文件名判断变体，又把它换成控制台版，桌面入口静默消失。
function Get-ExactAsset {
    param($Assets, [string]$Name)
    foreach ($asset in @($Assets)) {
        if ($asset.name -eq $Name) { return $asset }
    }
    return $null
}

function Get-RequiredAsset {
    param($Assets, [string]$Name, [string]$Purpose)
    $asset = Get-ExactAsset -Assets $Assets -Name $Name
    if (-not $asset) {
        throw "发布里没有 $Name（$Purpose）。为避免装上来路不明的文件，安装已中止；请到 https://github.com/$RepoOwner/$RepoName/releases 手动下载。"
    }
    return $asset
}

# 选资产：优先三件套（CLI / 桌面版 / 图标），只有发布明确提供了同名 zip 才走压缩包。
# 返回的对象里没选到的项是 $null，由调用方决定是报错还是换路径。
function Resolve-InstallAssets {
    param($Assets, [string]$Arch)
    $cli = Get-ExactAsset -Assets $Assets -Name "sis-windows-$Arch.exe"
    $desktop = Get-ExactAsset -Assets $Assets -Name "sis-desktop-windows-$Arch.exe"
    $icon = Get-ExactAsset -Assets $Assets -Name $IconFileName
    $zip = Get-ExactAsset -Assets $Assets -Name "sis-windows-$Arch.zip"
    return [pscustomobject]@{
        Cli     = $cli
        Desktop = $desktop
        Icon    = $icon
        Zip     = $zip
    }
}

function Invoke-WithRetry {
    param(
        [scriptblock]$ScriptBlock,
        [int]$MaxRetries = 3,
        [int]$DelaySec = 3
    )
    $lastErr = $null
    for ($i = 0; $i -lt $MaxRetries; $i++) {
        try {
            return & $ScriptBlock
        } catch {
            $lastErr = $_
            if ($i -lt $MaxRetries - 1) {
                Write-Info "下载失败，$( $i + 1 )/$MaxRetries，重试中...（$($_.Exception.Message)）"
                Start-Sleep -Seconds $DelaySec
            }
        }
    }
    throw $lastErr
}

function Save-Asset {
    param([string]$Url, [string]$Destination)
    Invoke-WithRetry -ScriptBlock {
        Invoke-WebRequest -Uri $Url -OutFile $Destination -UseBasicParsing -TimeoutSec 120
    }
}

# 解析 sha256sum 的两种输出："<hex>  <file>"（文本模式）与 "<hex> *<file>"（binary 模式）。
# 刻意不按空白切分后取最后一个字段：文件名允许带空格，那样会截断成最后一段，校验永远不过。
# 做法是先认掉前 64 位十六进制，剩下的部分去掉前导空白与可选 * 就是文件名。
function ConvertFrom-ChecksumText {
    param([string]$Text)
    $map = @{}
    foreach ($rawLine in ($Text -split "`n")) {
        $line = $rawLine.Trim()
        if (-not $line) { continue }
        if ($line.StartsWith("#")) { continue }
        if ($line -notmatch '^([0-9A-Fa-f]{64})[ \t]+\*?(.+)$') { continue }
        $digest = $Matches[1].ToLowerInvariant()
        $name = $Matches[2].Trim()
        if (-not $name) { continue }
        $map[$name.ToLowerInvariant()] = $digest
    }
    return $map
}

function Get-Sha256 {
    param([string]$Path)
    return (Get-FileHash -Path $Path -Algorithm SHA256).Hash.ToLowerInvariant()
}

function Get-ChecksumMap {
    param($Assets)
    $asset = Get-RequiredAsset -Assets $Assets -Name $ChecksumAsset -Purpose "校验和文件"
    $url = Add-MirrorPrefix -Url $asset.browser_download_url
    Write-Info "正在下载 $ChecksumAsset ..."

    $text = Invoke-WithRetry -ScriptBlock {
        $response = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 60
        $content = $response.Content
        if ($content -is [byte[]]) {
            $content = [System.Text.Encoding]::UTF8.GetString($content)
        }
        return $content
    }

    if (-not $text) {
        throw "下载到的 $ChecksumAsset 是空的，无法校验下载内容；安装已中止。"
    }
    $map = ConvertFrom-ChecksumText -Text $text
    if ($map.Count -eq 0) {
        throw "$ChecksumAsset 里没有任何可用的校验和；安装已中止。"
    }
    return $map
}

# 比对摘要。不一致时把期望值与实际值都打出来：用户能拿去核对，也知道不是"下载失败"这种
# 含糊的结论。清单里没有这个条目同样中止——拿不到期望值就没法判断内容是否可信。
function Assert-Checksum {
    param([string]$Path, [string]$AssetName, $Sums)
    if ($null -eq $Sums) { return }

    $key = $AssetName.ToLowerInvariant()
    if (-not $Sums.ContainsKey($key)) {
        throw "$ChecksumAsset 里没有 $AssetName 的摘要，无法确认下载内容是否被篡改或损坏；安装已中止。"
    }

    $expected = $Sums[$key]
    $actual = Get-Sha256 -Path $Path
    if ($actual -ne $expected) {
        throw "SHA256 校验失败：$AssetName 与发布清单不一致。`n  期望: $expected`n  实际: $actual`n下载内容可能被镜像或代理替换，安装已中止。"
    }
    Write-Success "SHA256 校验通过: $AssetName"
}

# 覆盖前先把旧文件挪成 .backup：Windows 上正在运行的 exe 不能被覆盖，挪走比删掉安全，
# 换文件失败时旧版本还在。
function Replace-File {
    param([string]$Source, [string]$Target)
    if (Test-Path $Target) {
        $backup = "$Target.backup"
        Remove-Item -Path $backup -Force -ErrorAction SilentlyContinue
        Move-Item -Path $Target -Destination $backup -Force -ErrorAction SilentlyContinue
    }
    Move-Item -Path $Source -Destination $Target -Force
}

# 装完必须证明二进制真的能跑。sis-desktop.exe 是 GUI 子系统程序，从控制台启动仍会继承
# 输出句柄，`version` 的输出同样拿得到——拿不到就说明文件是坏的（或被杀软隔离了）。
function Assert-RunsVersion {
    param([string]$Path, [string]$Label)
    $output = $null
    try {
        $output = & $Path version 2>$null
    } catch {
        throw "$Label 无法启动（$Path）：$_"
    }
    if ($LASTEXITCODE -ne 0) {
        throw "$Label 无法运行（version 退出码 $LASTEXITCODE），下载到的文件可能是坏的，安装已中止。"
    }
    if (-not $output) {
        throw "$Label 运行了但没有输出 version 信息（$Path），文件可能不完整，安装已中止。"
    }
    Write-Success "$Label 验证成功: $output"
    return $output
}

# 三个文件一起就位：sis.exe 是命令行版（PATH 里给 sis 命令用），sis-desktop.exe 是窗口版
# （快捷方式指向它），SwiftInstall.ico 是快捷方式图标。少任何一个，用户装完都没有可点的入口。
function Install-BinarySet {
    param([string]$CliPath, [string]$DesktopPath, [string]$IconPath)

    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }

    Replace-File -Source $CliPath -Target (Join-Path $InstallDir $CliFileName)
    Replace-File -Source $DesktopPath -Target (Join-Path $InstallDir $DesktopFileName)
    Replace-File -Source $IconPath -Target (Join-Path $InstallDir $IconFileName)

    Write-Success "已安装到: $InstallDir"
    Write-Info "  $CliFileName（命令行版）"
    Write-Info "  $DesktopFileName（窗口版，快捷方式指向它）"
    Write-Info "  $IconFileName（快捷方式图标）"
}

function Test-InstalledBinaries {
    $cliPath = Join-Path $InstallDir $CliFileName
    $desktopPath = Join-Path $InstallDir $DesktopFileName
    $iconPath = Join-Path $InstallDir $IconFileName

    foreach ($item in @(
            @{ Path = $cliPath; Label = "命令行版 $CliFileName" },
            @{ Path = $desktopPath; Label = "桌面版 $DesktopFileName" },
            @{ Path = $iconPath; Label = "图标 $IconFileName" })) {
        if (-not (Test-Path $item.Path)) {
            throw "安装目录里缺少 $($item.Label)（$($item.Path)），安装不完整。"
        }
    }

    Assert-RunsVersion -Path $cliPath -Label "命令行版 $CliFileName" | Out-Null
    Assert-RunsVersion -Path $desktopPath -Label "桌面版 $DesktopFileName" | Out-Null
}

function Install-FromAssets {
    param($Plan, $Sums, [string]$WorkDir)

    $cliPath = Join-Path $WorkDir $Plan.Cli.name
    $desktopPath = Join-Path $WorkDir $Plan.Desktop.name
    $iconPath = Join-Path $WorkDir $Plan.Icon.name

    Write-Info "正在下载 $($Plan.Cli.name) ..."
    Save-Asset -Url (Add-MirrorPrefix -Url $Plan.Cli.browser_download_url) -Destination $cliPath
    Assert-Checksum -Path $cliPath -AssetName $Plan.Cli.name -Sums $Sums
    Assert-RunsVersion -Path $cliPath -Label "命令行版 $($Plan.Cli.name)" | Out-Null

    Write-Info "正在下载 $($Plan.Desktop.name) ..."
    Save-Asset -Url (Add-MirrorPrefix -Url $Plan.Desktop.browser_download_url) -Destination $desktopPath
    Assert-Checksum -Path $desktopPath -AssetName $Plan.Desktop.name -Sums $Sums
    Assert-RunsVersion -Path $desktopPath -Label "桌面版 $($Plan.Desktop.name)" | Out-Null

    Write-Info "正在下载 $($Plan.Icon.name) ..."
    Save-Asset -Url (Add-MirrorPrefix -Url $Plan.Icon.browser_download_url) -Destination $iconPath
    Assert-Checksum -Path $iconPath -AssetName $Plan.Icon.name -Sums $Sums

    Install-BinarySet -CliPath $cliPath -DesktopPath $desktopPath -IconPath $iconPath
}

# 压缩包路径只在发布明确提供同名 zip 时才会走到。zip 的摘要覆盖包内所有文件，校验一次即可；
# 包内文件名不固定，所以这里按"是不是 desktop"区分 CLI 与窗口版。
function Install-FromZip {
    param($ZipAsset, $IconAsset, $Sums, [string]$WorkDir)

    $zipPath = Join-Path $WorkDir $ZipAsset.name
    Write-Info "正在下载 $($ZipAsset.name) ..."
    Save-Asset -Url (Add-MirrorPrefix -Url $ZipAsset.browser_download_url) -Destination $zipPath
    Assert-Checksum -Path $zipPath -AssetName $ZipAsset.name -Sums $Sums

    $extractDir = Join-Path $WorkDir "extract"
    Write-Info "正在解压 $($ZipAsset.name) ..."
    Expand-Archive -Path $zipPath -DestinationPath $extractDir -Force

    $cli = Get-ChildItem -Path $extractDir -Recurse -Filter "*.exe" |
        Where-Object { $_.Name -notmatch "desktop" } | Select-Object -First 1
    $desktop = Get-ChildItem -Path $extractDir -Recurse -Filter "*.exe" |
        Where-Object { $_.Name -match "desktop" } | Select-Object -First 1

    if (-not $cli) {
        throw "压缩包 $($ZipAsset.name) 里没有可执行文件，安装已中止。"
    }
    if (-not $desktop) {
        throw "压缩包 $($ZipAsset.name) 里没有桌面版（sis-desktop*.exe），装完不会有窗口入口，安装已中止。"
    }

    $iconPath = $null
    $iconInZip = Get-ChildItem -Path $extractDir -Recurse -Filter "*.ico" | Select-Object -First 1
    if ($iconInZip) {
        $iconPath = $iconInZip.FullName
    } elseif ($IconAsset) {
        $iconPath = Join-Path $WorkDir $IconAsset.name
        Write-Info "正在下载 $($IconAsset.name) ..."
        Save-Asset -Url (Add-MirrorPrefix -Url $IconAsset.browser_download_url) -Destination $iconPath
        Assert-Checksum -Path $iconPath -AssetName $IconAsset.name -Sums $Sums
    } else {
        throw "压缩包里没有 .ico，发布里也没有 $IconFileName，装完快捷方式会没有图标，安装已中止。"
    }

    Assert-RunsVersion -Path $cli.FullName -Label "命令行版 $($cli.Name)" | Out-Null
    Assert-RunsVersion -Path $desktop.FullName -Label "桌面版 $($desktop.Name)" | Out-Null

    Install-BinarySet -CliPath $cli.FullName -DesktopPath $desktop.FullName -IconPath $iconPath
}

function Test-SkipVerify {
    if ($SkipVerify) { return $true }
    $envValue = "$env:SIS_SKIP_VERIFY"
    return ($envValue -eq "1") -or ($envValue -ieq "true") -or ($envValue -ieq "yes")
}

function Install-SwiftInstall {
    $arch = Get-TargetArch
    Write-Info "CPU 架构: $arch"

    $release = Get-LatestRelease
    $assets = @($release.assets)
    $version = $release.tag_name

    $mirrorLabel = Get-MirrorLabel
    if ($mirrorLabel) {
        Write-Info "使用镜像加速: $mirrorLabel"
    }

    $plan = Resolve-InstallAssets -Assets $assets -Arch $arch
    if ($arch -eq "arm64" -and (-not $plan.Cli) -and (-not $plan.Zip)) {
        # 发布矩阵暂时只有 windows/amd64。arm64 机器上装 amd64 版（Windows on ARM 会以
        # x64 模拟运行）比直接失败有用，但必须说清楚装的是哪个资产，不能悄悄替换。
        $arch = "amd64"
        Write-Warn "这个发布没有 Windows arm64 构建，改装 amd64 版（Windows on ARM 会以 x64 模拟运行）。"
        $plan = Resolve-InstallAssets -Assets $assets -Arch $arch
    }

    $useZip = ($null -ne $plan.Zip) -and ($null -eq $plan.Cli)
    if ($useZip) {
        Write-Info "发布里提供的是压缩包: $($plan.Zip.name)"
    } else {
        if (-not $plan.Cli) {
            throw "发布 $version 里没有 sis-windows-$arch.exe。为避免装上来路不明的文件，安装已中止；请到 https://github.com/$RepoOwner/$RepoName/releases 手动下载。"
        }
        if (-not $plan.Desktop) {
            throw "发布 $version 里没有 sis-desktop-windows-$arch.exe。装上没有窗口版，快捷方式会指向一个点了没反应的命令，安装已中止。"
        }
        if (-not $plan.Icon) {
            throw "发布 $version 里没有 $IconFileName，快捷方式会没有图标，安装已中止。"
        }
    }

    $sums = $null
    if (Test-SkipVerify) {
        Write-Warn "============================================================"
        Write-Warn "  已跳过 SHA256 校验：下载内容未经核对，可能被镜像或代理替换。"
        Write-Warn "  只在你清楚来源与风险时使用。"
        Write-Warn "============================================================"
    } else {
        $sums = Get-ChecksumMap -Assets $assets
    }

    $workDir = Join-Path $env:TEMP "sis_install_$([System.IO.Path]::GetRandomFileName())"
    New-Item -ItemType Directory -Path $workDir -Force | Out-Null
    try {
        if ($useZip) {
            Install-FromZip -ZipAsset $plan.Zip -IconAsset $plan.Icon -Sums $sums -WorkDir $workDir
        } else {
            Install-FromAssets -Plan $plan -Sums $sums -WorkDir $workDir
        }
    } finally {
        Remove-Item -Path $workDir -Recurse -Force -ErrorAction SilentlyContinue
    }

    Test-InstalledBinaries

    return (Join-Path $InstallDir $CliFileName)
}

function Add-ToPath {
    param([string]$TargetDir)

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $machinePath = [Environment]::GetEnvironmentVariable("Path", "Machine")

    $pathEntries = @($userPath -split ";" | Where-Object { $_ -ne "" })
    $found = $false
    foreach ($p in $pathEntries) {
        if ($p -and ($p.TrimEnd('\') -eq $TargetDir.TrimEnd('\') -or $p -eq $TargetDir)) {
            $found = $true
            break
        }
    }
    if ($found) {
        Write-Info "安装目录已在用户 PATH 中。"
        return
    }

    $machineEntries = @($machinePath -split ";" | Where-Object { $_ -ne "" })
    foreach ($p in $machineEntries) {
        if ($p -and ($p.TrimEnd('\') -eq $TargetDir.TrimEnd('\') -or $p -eq $TargetDir)) {
            Write-Info "安装目录已在系统 PATH 中。"
            return
        }
    }

    Write-Info "正在将 $TargetDir 添加到用户 PATH..."
    if ($userPath) {
        $newPath = "$userPath;$TargetDir"
    } else {
        $newPath = $TargetDir
    }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    $env:Path = "$env:Path;$TargetDir"
    Write-Success "已添加到用户 PATH。"
}

function Test-WingetAvailable {
    $wg = Get-Command winget -ErrorAction SilentlyContinue -CommandType Application
    if (-not $wg) {
        Write-Warn "未检测到 winget。SwiftInstall 依赖 winget 作为包管理器。"
        Write-Warn "Windows 11 已预装 winget；Windows 10 用户请从 Microsoft Store 安装 App Installer。"
        return $false
    }
    Write-Info "winget 已就绪: $($wg.Source)"
    return $true
}

try {
    Write-Info "开始安装 SwiftInstall..."

    $hasWinget = Test-WingetAvailable

    $binaryPath = Install-SwiftInstall

    # 装完必须有一个能点开的东西。没有入口的软件，对不熟悉命令行的人来说等于没装：
    # 他会去开始菜单找，找不到就认为安装失败了。快捷方式指向 sis-desktop.exe（窗口版），
    # 上一步已经确保它和图标都在安装目录里。
    try {
        $shortcutOut = & $binaryPath shortcut 2>&1
        if ($LASTEXITCODE -eq 0) {
            $shortcutOut | Where-Object { $_ } | ForEach-Object { Write-Info $_ }
        } else {
            Write-Warn ($shortcutOut -join ' ')
        }
    } catch {
        Write-Warn "创建快捷方式失败（不影响命令行使用）：$_"
    }

    Add-ToPath -TargetDir $InstallDir

    Write-Host ""
    Write-Success "SwiftInstall 安装完成！"
    Write-Host ""
    Write-Host "  安装路径: $binaryPath" -ForegroundColor Gray
    Write-Host "  桌面版:   $(Join-Path $InstallDir $DesktopFileName)" -ForegroundColor Gray
    Write-Host "  使用方式: sis install    # 批量安装" -ForegroundColor Gray
    Write-Host "            sis list       # 查看清单" -ForegroundColor Gray
    Write-Host "            sis shortcut   # 重建开始菜单 / 桌面快捷方式" -ForegroundColor Gray
    Write-Host ""

    if (-not $hasWinget) {
        Write-Warn "请先安装 winget，然后重新打开终端使用 sis。"
    }

    Write-Info "提示: 如果 `sis` 命令无法识别，请重新打开 PowerShell 窗口。"
} finally {
    $ErrorActionPreference = $savedEAP
}
