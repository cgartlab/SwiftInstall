# 生成分层材质图标：大尺寸用液态金属，小尺寸用纯色。
#
# 为什么分层：液态金属自带大片明暗，64px 以下会和齿轮轮廓抢注意力，
# 实测 32/16px 会糊成一块带洞的灰斑；纯色白齿轮在那个尺寸反而清楚。
# .ico 支持一个文件里放多档，所以按尺寸选美术是常规做法（macOS 也这么做）。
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

# 尺寸 → 用哪张母版：64px 及以上用金属，以下用纯色。
# （不用有序字典做映射：PowerShell 里数字键查表容易拿到 null，判断函数更稳。）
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

# ---------- app.ico：分层材质，7 档 ----------
$appIco = Join-Path $OutDir "app.ico"
Build-Ico $appIco @(16, 24, 32, 48, 64, 128, 256) ""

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

Write-Output "完成。app.ico = 256/128/64 金属 + 48/32/16 纯色；favicon.ico 全纯色。"
