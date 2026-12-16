param([Parameter(Mandatory=$true)][string]$Archive)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression.FileSystem
$root = Split-Path $PSScriptRoot -Parent
$zip = [IO.Compression.ZipFile]::OpenRead((Resolve-Path $Archive).Path)
try {
    foreach ($weight in @('Regular','Medium','SemiBold','Bold','Black')) {
        $name = "Barlow-$weight.ttf"
        $entry = $zip.GetEntry("Barlow/$name")
        if ($null -eq $entry) { throw "Missing Barlow/$name" }
        [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, (Join-Path $root "fonts/$name"), $true)
    }
} finally { $zip.Dispose() }
