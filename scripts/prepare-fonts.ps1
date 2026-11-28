$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$cache = Join-Path $root '.cache'
$fonts = Join-Path $root 'cmd/portis-desktop/frontend/public/fonts'
$name = 'NotoSansSC-Regular.otf'
$file = Join-Path $cache $name
$hash = 'FAA6C9DF652116DDE789D351359F3D7E5D2285A2B2A1F04A2D7244DF706D5EA9'
$revision = '523d033d6cb47f4a80c58a35753646f5c3608a78'
$url = "https://raw.githubusercontent.com/notofonts/noto-cjk/$revision/Sans/SubsetOTF/SC/$name"
New-Item -ItemType Directory -Path $cache,$fonts -Force | Out-Null

if (!(Test-Path -LiteralPath $file -PathType Leaf)) {
    $pending = Join-Path $cache ('font-' + [guid]::NewGuid().ToString('N') + '.tmp')
    try {
        curl.exe --silent --show-error --fail --location --proto '=https' --proto-redir '=https' --max-time 180 --output $pending $url
        if ($LASTEXITCODE -ne 0 -or (Get-FileHash -LiteralPath $pending -Algorithm SHA256).Hash -cne $hash) {
            throw 'Could not verify the Noto Sans SC font.'
        }
        if (!(Test-Path -LiteralPath $file)) { Move-Item -LiteralPath $pending -Destination $file }
    } finally {
        if (Test-Path -LiteralPath $pending) { Remove-Item -LiteralPath $pending }
    }
}
if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -cne $hash) {
    throw 'The cached Noto Sans SC font has the wrong SHA-256. Remove it before building.'
}
# Vite copies every public asset, including generated files left by older builds.
foreach ($nameFromPreviousBuild in @('harmonyos-sans.ttf','harmonyos-sans-sc.ttf','harmonyos-license.txt')) {
    $old = Join-Path $fonts $nameFromPreviousBuild
    if (Test-Path -LiteralPath $old -PathType Leaf) { Remove-Item -LiteralPath $old }
}
Copy-Item -LiteralPath $file -Destination (Join-Path $fonts $name)
