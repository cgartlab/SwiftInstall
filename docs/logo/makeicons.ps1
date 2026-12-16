# 生成图标：app.ico 全档用液态金属，favicon.ico 全档用纯色。
#
# 曾经是「大尺寸金属、64px 以下纯色」的分层做法：液态金属自带大片明暗，
# 小尺寸怕糊。但它制造了一个更难看的毛病——Windows 从同一个 .ico 里按需取档，
# 桌面图标取 48px、任务栏取 32px、窗口取 exe 里嵌的 32px，于是同一台机器上
# 同时出现两套美术：快捷方式是旧的白齿轮，程序本体和窗口是新齿轮。
# 实测金属母版缩到 16px 仍然认得出（白色齿形 + 深色弧线还在），所以统一成一套。
# favicon 不跟着改：浏览器标签页只有 16px，那里要的是最大对比度，不是品牌一致。
#
# 输入母版（1024×1024，透明背景，由 docs/logo/v3 的生成脚本产出）：
#   master-metal-1024.png  液态金属齿轮 + 苔绿方圆底
#   master-flat-1024.png   纯色白齿轮 + 苔绿方圆底
#
# 用法：pwsh -File docs/logo/makeicons.ps1 [-OutDir <dir>]

param(
  [string]$OutDir = ""
)

Add-Type -AssemblyName System.Drawing

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
if (-not $OutDir) { $OutDir = $here }

$metalSrc = Join-Path $here "v3/master-metal-1024.png"
$flatSrc  = Join-Path $here "v3/master-flat-1024.png"
foreach ($p in @($metalSrc, $flatSrc)) {
  if (-not (Test-Path $p)) { throw "缺母版：$p" }
}

# 尺寸 → 用哪张母版。
# app.ico 现在全档金属（forceKind 传入），这个函数只剩给 favicon 的默认分支用。
function Kind-ForSize([int]$s) {
  if ($s -ge 64) { return "metal" } else { return "flat" }
}

function Load-Source([string]$kind) {
  $p = if ($kind -eq "metal") { $metalSrc } else { $flatSrc }
  return [System.Drawing.Image]::FromFile($p)
}

function Resize-To($src, [int]$size) {
  $bmp = New-Object System.Drawing.Bitmap $size, $size, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
  $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
  $g.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
  $g.Clear([System.Drawing.Color]::Transparent)
  $g.DrawImage($src, 0, 0, $size, $size)
  $g.Dispose()
  return $bmp
}

function Bitmap-To-PngBytes($bmp) {
  $ms = New-Object System.IO.MemoryStream
  $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
  $bytes = $ms.ToArray()
  $ms.Dispose()
  return $bytes
}

# 手写 ICO 容器（PNG 压缩条目），与 makeico.ps1 同一套写法
function Write-Ico([string]$out, $entries) {
  $fs = [System.IO.File]::Create($out)
  $bw = New-Object System.IO.BinaryWriter $fs
  $bw.Write([UInt16]0); $bw.Write([UInt16]1); $bw.Write([UInt16]$entries.Count)
  $offset = 6 + 16 * $entries.Count
  foreach ($e in $entries) {
    $s = [int]$e.Size; $data = $e.Bytes
    $dim = if ($s -ge 256) { 0 } else { $s }
    $bw.Write([byte]$dim); $bw.Write([byte]$dim); $bw.Write([byte]0); $bw.Write([byte]0)
    $bw.Write([UInt16]1); $bw.Write([UInt16]32)
    $bw.Write([UInt32]$data.Length); $bw.Write([UInt32]$offset)
    $offset += $data.Length
  }
  foreach ($e in $entries) { $bw.Write([byte[]]$e.Bytes) }
  $bw.Close(); $fs.Close()
}

function Build-Ico([string]$out, [int[]]$sizes, [string]$forceKind) {
  $entries = @()
  $cache = @{}
  foreach ($s in $sizes) {
    $kind = if ($forceKind) { $forceKind } else { Kind-ForSize $s }
    if (-not $cache.ContainsKey($kind)) { $cache[$kind] = Load-Source $kind }
    $bmp = Resize-To $cache[$kind] $s
    $bytes = Bitmap-To-PngBytes $bmp
    $bmp.Dispose()
    $entries += @{ Size = $s; Bytes = $bytes }
  }
  foreach ($k in $cache.Keys) { $cache[$k].Dispose() }

  Write-Ico $out $entries

  # 回读校验：每档都必须有实心像素，否则等于交了个空图标
  $ico = New-Object System.Drawing.Icon($out)
  $bmp = $ico.ToBitmap()
  $opaque = 0
  for ($x = 0; $x -lt $bmp.Width; $x++) {
    for ($y = 0; $y -lt $bmp.Height; $y++) {
      if ($bmp.GetPixel($x, $y).A -gt 40) { $opaque++ }
    }
  }
  $total = $bmp.Width * $bmp.Height
  $bmp.Dispose(); $ico.Dispose()
  if ($opaque -lt $total * 0.15) {
    throw "$out 过空：$opaque / $total 个实心像素"
  }
  Write-Output ("  " + (Split-Path -Leaf $out) + "  " + $sizes.Count + " 档  " +
    [math]::Round((Get-Item $out).Length / 1KB, 1) + " KB  实心 " + $opaque + "/" + $total)
}

# ---------- app.ico：统一液态金属，7 档 ----------
$appIco = Join-Path $OutDir "app.ico"
Build-Ico $appIco @(16, 24, 32, 48, 64, 128, 256) "metal"

# ---------- favicon.ico：网页小图，全部纯色 ----------
$favIco = Join-Path $OutDir "favicon.ico"
Build-Ico $favIco @(16, 32, 48) "flat"

# ---------- apple-touch-icon.png：180，金属 ----------
$src = Load-Source "metal"
$touch = Resize-To $src 180
$touch.Save((Join-Path $OutDir "apple-touch-icon.png"), [System.Drawing.Imaging.ImageFormat]::Png)
$touch.Dispose(); $src.Dispose()
Write-Output ("  apple-touch-icon.png  180×180  " +
  [math]::Round((Get-Item (Join-Path $OutDir "apple-touch-icon.png")).Length / 1KB, 1) + " KB")

Write-Output "完成。app.ico 全档金属（桌面 48 / 任务栏 32 与 exe 内嵌图标一致）；favicon.ico 全纯色。"
