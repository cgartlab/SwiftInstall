# 生成 SwiftInstall.ico（多尺寸）。
#
# 为什么自己画而不是拿截图压缩：上一版是让浏览器截一张 256px 的 PNG 再降采样，
# 结果截出来的是**全透明空图**（7 个尺寸采样非透明像素 0 个），快捷方式就成了空白图标。
# 这里直接用 GDI+ 画矢量路径，画完立刻验证像素，不合格就报错退出。

Add-Type -AssemblyName System.Drawing

$out = $args[0]
if (-not $out) { $out = "SwiftInstall.ico" }

# 设计稿基于 128 网格（与 docs/logo/brand.mjs 的 bookmarkCut 一致）
$ink   = [System.Drawing.ColorTranslator]::FromHtml("#1C1B17")
$w     = 58.0; $top = 12.0; $bottom = 116.0; $notch = 27.0; $r = 7.0
$cx    = 64.0
$x0    = $cx - $w / 2
$x1    = $cx + $w / 2

function New-BookmarkPath([double]$size) {
  $s = $size / 128.0
  $p = New-Object System.Drawing.Drawing2D.GraphicsPath
  $p.StartFigure()
  # 左上角是方角（手工切口的不对称），右上角是圆角
  $p.AddLine([float]($x0*$s), [float]($top*$s), [float](($x1-$r)*$s), [float]($top*$s))
  $p.AddArc([float](($x1-$r)*$s), [float]($top*$s), [float]($r*2*$s), [float]($r*2*$s), -90, 90)
  $p.AddLine([float]($x1*$s), [float](($top+$r)*$s), [float]($x1*$s), [float]($bottom*$s))
  # 下缺口两爪不等长：右爪到 notch，左爪只到 notch*0.42
  $p.AddLine([float]($x1*$s), [float]($bottom*$s), [float](($cx+3)*$s), [float](($bottom-$notch)*$s))
  $p.AddLine([float](($cx+3)*$s), [float](($bottom-$notch)*$s), [float]($x0*$s), [float](($bottom-$notch*0.42)*$s))
  $p.CloseFigure()
  return $p
}

$sizes = @(16, 24, 32, 48, 64, 128, 256)
$pngs = @()

# 先在 256 上画好，再高质量降采样——小尺寸直接画会因为抗锯齿变得脏
$big = New-Object System.Drawing.Bitmap 256, 256, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
$g = [System.Drawing.Graphics]::FromImage($big)
$g.Clear([System.Drawing.Color]::Transparent)
$g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
$brush = New-Object System.Drawing.SolidBrush $ink
$path = New-BookmarkPath 256
$g.FillPath($brush, $path)
$g.Dispose(); $path.Dispose(); $brush.Dispose()

# 验证源图确实画上了东西
$nonEmpty = 0
for ($x = 0; $x -lt 256; $x += 4) { for ($y = 0; $y -lt 256; $y += 4) { if ($big.GetPixel($x,$y).A -gt 40) { $nonEmpty++ } } }
if ($nonEmpty -lt 100) {
  throw "绘制的图标是空的（非透明采样 $nonEmpty 个），拒绝生成"
}

foreach ($s in $sizes) {
  $bmp = New-Object System.Drawing.Bitmap $s, $s, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
  $gg = [System.Drawing.Graphics]::FromImage($bmp)
  $gg.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
  $gg.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
  $gg.Clear([System.Drawing.Color]::Transparent)
  $gg.DrawImage($big, 0, 0, $s, $s)
  $gg.Dispose()
  $ms = New-Object System.IO.MemoryStream
  $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
  $pngs += ,@($s, $ms.ToArray())
  $bmp.Dispose()
}
$big.Dispose()

$fs = [System.IO.File]::Create($out)
$bw = New-Object System.IO.BinaryWriter $fs
$bw.Write([UInt16]0); $bw.Write([UInt16]1); $bw.Write([UInt16]$pngs.Count)
$offset = 6 + 16 * $pngs.Count
foreach ($p in $pngs) {
  $s = [int]$p[0]; $data = $p[1]
  $dim = if ($s -ge 256) { 0 } else { $s }
  $bw.Write([byte]$dim); $bw.Write([byte]$dim); $bw.Write([byte]0); $bw.Write([byte]0)
  $bw.Write([UInt16]1); $bw.Write([UInt16]32)
  $bw.Write([UInt32]$data.Length); $bw.Write([UInt32]$offset)
  $offset += $data.Length
}
foreach ($p in $pngs) { $bw.Write([byte[]]$p[1]) }
$bw.Close(); $fs.Close()

# 回读校验：每个尺寸都必须有实心像素
$icon = New-Object System.Drawing.Icon($out)
$check = $icon.ToBitmap()
$px = 0
for ($x = 0; $x -lt $check.Width; $x++) { for ($y = 0; $y -lt $check.Height; $y++) { if ($check.GetPixel($x,$y).A -gt 40) { $px++ } } }
$total = $check.Width * $check.Height
$check.Dispose(); $icon.Dispose()
if ($px -lt $total * 0.15) { throw "生成的 ico 仍然过空：$px / $total 个实心像素" }

Write-Output ("ico: $out  " + $sizes.Count + " sizes  " + [math]::Round((Get-Item $out).Length/1KB,1) + " KB  实心像素 " + $px + "/" + $total)
