add-type -AssemblyName System.Drawing

# 从 256px 渲染图降采样，拼成多尺寸 .ico（Vista+ 允许 PNG 条目）
$src = $args[0]      # 256 png
$dst = $args[1]      # 输出 ico
$sizes = @(16, 24, 32, 48, 64, 128, 256)

$img = [System.Drawing.Image]::FromFile($src)
$pngs = @()
foreach ($s in $sizes) {
  $bmp = New-Object System.Drawing.Bitmap $s, $s
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
  $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
  $g.Clear([System.Drawing.Color]::Transparent)
  $g.DrawImage($img, 0, 0, $s, $s)
  $g.Dispose()
  $ms = New-Object System.IO.MemoryStream
  $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
  $pngs += ,@($s, $ms.ToArray())
  $bmp.Dispose()
}
$img.Dispose()

$fs = [System.IO.File]::Create($dst)
$bw = New-Object System.IO.BinaryWriter $fs
$bw.Write([UInt16]0)              # reserved
$bw.Write([UInt16]1)              # type = icon
$bw.Write([UInt16]$pngs.Count)    # count
$offset = 6 + 16 * $pngs.Count
foreach ($p in $pngs) {
  $s = [int]$p[0]; $data = $p[1]
  $dim = if ($s -ge 256) { 0 } else { $s }
  $bw.Write([byte]$dim); $bw.Write([byte]$dim)
  $bw.Write([byte]0); $bw.Write([byte]0)   # colors, reserved
  $bw.Write([UInt16]1); $bw.Write([UInt16]32)
  $bw.Write([UInt32]$data.Length)
  $bw.Write([UInt32]$offset)
  $offset += $data.Length
}
foreach ($p in $pngs) { $bw.Write([byte[]]$p[1]) }
$bw.Close(); $fs.Close()
Write-Output ("ico: " + $dst + "  " + $sizes.Count + " sizes  " + [math]::Round((Get-Item $dst).Length/1KB,1) + " KB")
