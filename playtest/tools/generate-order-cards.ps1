# Generates order-cards HTML from a cooKINGS data file.
# Usage:
#   powershell -File generate-order-cards.ps1
#   powershell -File generate-order-cards.ps1 -DataFile data\cooKINGS.full.json -OutFile playtest\order-cards-full.html

param(
    [string]$DataFile = "playtest\cooKINGS.playtest.json",
    [string]$OutFile = "playtest\order-cards.html"
)

$root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$dataPath = if ([System.IO.Path]::IsPathRooted($DataFile)) { $DataFile } else { Join-Path $root $DataFile }
$outFile = if ([System.IO.Path]::IsPathRooted($OutFile)) { $OutFile } else { Join-Path $root $OutFile }
$data = Get-Content $dataPath -Raw | ConvertFrom-Json

$ingredientArt = @{
    dairy       = "ingredient cards/dairy.svg"
    vegetables  = "ingredient cards/vegetables.svg"
    meat        = "ingredient cards/meat.svg"
    fish        = "ingredient cards/fish.svg"
    fruits      = "ingredient cards/fruit.svg"
    eggs        = "ingredient cards/eggs.svg"
    flour       = "ingredient cards/flour.svg"
    sugar       = "ingredient cards/sugar.svg"
    mushrooms   = "ingredient cards/mushroom.svg"
    seafood     = "ingredient cards/seafood.svg"
    rice        = "ingredient cards/rice.svg"
    pasta       = $null   # art not made yet
    pepper_salt = "ingredient cards/Salt and pepper shakers.svg"
    spices      = "ingredient cards/spices.svg"
}

$displayName = @{
    pepper_salt = "pepper & salt"
}

function Encode-Path([string]$p) { return ($p -replace ' ', '%20') }

function Display-Name([string]$s) {
    if ($displayName.ContainsKey($s)) { return $displayName[$s] }
    return ($s -replace '_', ' ')
}

$cardHtml = New-Object System.Text.StringBuilder

foreach ($r in $data.recipes) {
    $time = if ($r.timeSeconds) { $r.timeSeconds } else { 90 }
    [void]$cardHtml.AppendLine('<div class="card">')
    [void]$cardHtml.AppendLine("  <h2>$([System.Net.WebUtility]::HtmlEncode($r.name))</h2>")
    [void]$cardHtml.AppendLine("  <div class=""meta"">$([System.Net.WebUtility]::HtmlEncode($r.cuisine)) &middot; ${time}s</div>")
    [void]$cardHtml.AppendLine('  <div class="reqs">')
    foreach ($p in $r.ingredients.PSObject.Properties) {
        $cat = $p.Name
        $icon = ""
        if ($ingredientArt.ContainsKey($cat) -and $ingredientArt[$cat]) {
            $src = Encode-Path ("../" + $ingredientArt[$cat])
            $icon = "<img src=""$src"" alt="""">"
        }
        [void]$cardHtml.AppendLine("    <span class=""req"">$icon<span>$(Display-Name $cat) x$($p.Value)</span></span>")
    }
    [void]$cardHtml.AppendLine('  </div>')
    $eqSrc = Encode-Path ("../equipment cards/" + $r.equipment + ".svg")
    [void]$cardHtml.AppendLine("  <div class=""equip""><img src=""$eqSrc"" alt=""""><span>$(Display-Name $r.equipment)</span></div>")
    [void]$cardHtml.AppendLine("  <div class=""fact"">$([System.Net.WebUtility]::HtmlEncode($r.fact))</div>")
    [void]$cardHtml.AppendLine('</div>')
}

$css = @'
@page { size: A4 portrait; margin: 6mm; }
* { box-sizing: border-box; }
body { margin: 0; font-family: 'Segoe UI', system-ui, sans-serif; background: #ddd; }
.sheet { display: grid; grid-template-columns: repeat(3, 63.5mm); grid-auto-rows: 88.9mm; gap: 3mm; padding: 3mm; justify-content: center; }
.card { width: 63.5mm; height: 88.9mm; background: linear-gradient(160deg, #3b7fd4, #275f9f); color: #fff; border-radius: 3mm; padding: 3.5mm; display: flex; flex-direction: column; overflow: hidden; box-shadow: 0 0 2px #0004; font-family: 'Martina', 'Segoe UI', system-ui, sans-serif; }
.card h2 { margin: 0; font-size: 6.5mm; line-height: 1; text-transform: uppercase; letter-spacing: .2mm; }
.meta { font-size: 2.6mm; opacity: .8; margin: 1mm 0 2mm; }
.reqs { display: flex; flex-wrap: wrap; gap: 1mm; }
.req { display: inline-flex; align-items: center; gap: 1mm; font-size: 2.9mm; background: #ffffff26; padding: .7mm 1.5mm; border-radius: 2mm; }
.req img { width: 4.2mm; height: 4.2mm; }
.equip { display: flex; align-items: center; gap: 1.5mm; font-size: 3.1mm; margin-top: 1.6mm; background: #00000030; border-radius: 2mm; padding: .8mm 1.5mm; align-self: flex-start; }
.equip img { width: 5.2mm; height: 5.2mm; }
.fact { margin-top: auto; font-size: 2.8mm; line-height: 1.3; background: #00000026; border-radius: 2mm; padding: 1.6mm; }
@media print {
  body { background: none; }
  .sheet { padding: 0; gap: 2.5mm; }
  .card { box-shadow: none; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
}
'@

$html = @"
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>cooKINGS - order cards (playtest)</title>
<style>
$css
</style>
</head>
<body>
<div class="sheet">
$($cardHtml.ToString())
</div>
</body>
</html>
"@

[System.IO.File]::WriteAllText($outFile, $html, (New-Object System.Text.UTF8Encoding($false)))
Write-Output "Wrote $outFile ($($data.recipes.Count) order cards)"
