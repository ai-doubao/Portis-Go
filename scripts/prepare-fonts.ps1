$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$cache = Join-Path $root '.cache'
$fonts = Join-Path $root 'cmd/portis-desktop/frontend/public/fonts'
$archive = Join-Path $cache 'HarmonyOS-Sans-v3.zip'
$hash = '475613CC1F99205A4371493DDB9CDF88446E01D09561FD01FFDEC2DC406E8D18'
$url = 'https://developer.huawei.com/images/download/next/HarmonyOS-Sans-v3.zip'
New-Item -ItemType Directory -Path $cache, $fonts -Force | Out-Null

if ((Test-Path -LiteralPath $archive) -and (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $hash) {
    throw 'The cached HarmonyOS Sans archive does not match its SHA-256. Remove it and build again.'
}
if (!(Test-Path -LiteralPath $archive)) {
    $tmp = Join-Path $cache ('fonts-' + [guid]::NewGuid().ToString('N') + '.tmp')
    try {
        curl.exe --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --max-time 180 --output $tmp $url
        if ($LASTEXITCODE -ne 0 -or (Get-FileHash -LiteralPath $tmp -Algorithm SHA256).Hash -ne $hash) {
            throw 'The original Huawei font archive could not be verified.'
        }
        Move-Item -LiteralPath $tmp -Destination $archive
    } finally {
        if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp }
    }
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
$zip = [IO.Compression.ZipFile]::OpenRead($archive)
try {
    $entries = [ordered]@{
        'HarmonyOS Sans/HarmonyOS_Sans/HarmonyOS_Sans_Regular.ttf' = 'harmonyos-sans.ttf'
        'HarmonyOS Sans/HarmonyOS_SansSC/HarmonyOS_SansSC_Regular.ttf' = 'harmonyos-sans-sc.ttf'
        'HarmonyOS Sans/LICENSE.txt' = 'harmonyos-license.txt'
    }
    foreach ($item in $entries.GetEnumerator()) {
        $entry = $zip.GetEntry($item.Key)
        if (!$entry) { throw "Missing font archive entry $($item.Key)" }
        [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, (Join-Path $fonts $item.Value), $true)
    }
} finally {
    $zip.Dispose()
}
