# PowerShell 7 on Windows. The Bridge section previews include a 40-unit margin.
param([Parameter(Mandatory)][string]$Directory)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
$dir=(Resolve-Path $Directory).Path
$refs=Get-Content "$dir/refs.json" -Raw|ConvertFrom-Json
foreach($g in ($refs|Group-Object png)){
    $bitmap=[Drawing.Bitmap]::new($g.Name)
    foreach($r in $g.Group){
        $dest=[Drawing.Bitmap]::new(393,852)
        $gc=[Drawing.Graphics]::FromImage($dest)
        $gc.InterpolationMode=[Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
        $gc.PixelOffsetMode=[Drawing.Drawing2D.PixelOffsetMode]::Half
        $gc.DrawImage($bitmap,[Drawing.Rectangle]::new(0,0,393,852),[single](($r.x+40)*$r.scale),[single](($r.y+40)*$r.scale),[single](393*$r.scale),[single](852*$r.scale),[Drawing.GraphicsUnit]::Pixel)
        $gc.Dispose()
        $dest.Save("$dir/ref$($r.i).png",[Drawing.Imaging.ImageFormat]::Png)
        $dest.Dispose()
    }
    $bitmap.Dispose()
}
$assemblies=@([Drawing.Bitmap].Assembly.Location,[Drawing.Color].Assembly.Location,[System.ComponentModel.TypeConverter].Assembly.Location,[System.ComponentModel.Component].Assembly.Location)
$assemblies+=(Get-ChildItem "$PSHOME/System.Private.Windows.*.dll").FullName
Add-Type -ReferencedAssemblies $assemblies -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Imaging;
public static class CompareFrames {
 public static double[] Run(string dir,int i){
 using(var a=new Bitmap(dir+"/ref"+i+".png"))
 using(var b=new Bitmap(dir+"/ui"+i+".png"))
 using(var d=new Bitmap(393,852)){
 if(b.Width!=393||b.Height!=852)throw new Exception("Unexpected Flutter viewport");
 long sum=0,bad=0;
 for(int y=0;y<852;y++)for(int x=0;x<393;x++){
 var c=a.GetPixel(x,y);var e=b.GetPixel(x,y);
 int r=Math.Abs(c.R-e.R),g=Math.Abs(c.G-e.G),z=Math.Abs(c.B-e.B);
 sum+=r+g+z;
 if(Math.Max(r,Math.Max(g,z))>32)bad++;
 d.SetPixel(x,y,Color.FromArgb(r,g,z));
 }
 d.Save(dir+"/diff"+i+".png",ImageFormat.Png);
 return new double[]{sum/(393.0*852*3),100.0*bad/(393*852)};
 }
 }
}
'@
$html='<meta charset=utf-8><title>Торга · 35 экранов</title><style>body{background:#eef1ed;color:#142d23;font:16px system-ui;margin:2%}section{display:flex;gap:12px}img{width:min(30vw,393px)}h2{margin-top:42px}</style><h1>Торга · Figma и Flutter</h1><p>393 × 852 · Слева эталон, по центру Flutter, справа абсолютная разница RGB. Метрики — среднее отклонение канала из 255 и доля пикселей с отклонением более 32 хотя бы в одном канале. Первая секция восстановлена из уменьшенного PNG. Снимки используют примеры из макета.</p>'
$results=foreach($r in $refs){
    $i=$r.i
    $metric=[CompareFrames]::Run($dir,$i)
    $name=[System.Net.WebUtility]::HtmlEncode($r.name)
    $html+="<h2 id='screen$i'>$($i+1). $name</h2><p>$('{0:F2} / {1:F2}%' -f $metric[0],$metric[1])</p><section><img alt='Figma' src=ref$i.png><img alt='Flutter' src=ui$i.png><img alt='RGB' src=diff$i.png></section>"
    [pscustomobject]@{Screen=$r.name;MAE=$metric[0];Above32=$metric[1]}
}
$html|Set-Content "$dir/index.html"
$results | Export-Csv "$dir/metrics.csv" -NoTypeInformation
$results|Measure-Object -Property MAE,Above32 -Average -Maximum -Minimum
