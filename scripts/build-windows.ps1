param(
    [string]$Version,
    [string]$OutDir
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (!$PSBoundParameters.ContainsKey('Version')) {
    $Version = [IO.File]::ReadAllText((Join-Path $root 'VERSION')).Trim()
}
if ($Version -cnotmatch '\A(?:0|[1-9][0-9]{0,2})(?:\.(?:0|[1-9][0-9]{0,2})){2}\z') {
    throw 'Version must be X.X.X with each number from 0 to 999 and no leading zeros.'
}
if (!$OutDir) { $OutDir = Join-Path $root 'dist' }
$OutDir = [IO.Path]::GetFullPath($OutDir)
$frontend = Join-Path $root 'cmd/portis-desktop/frontend'
$stage = Join-Path ([IO.Path]::GetTempPath()) ('portis-build-' + [guid]::NewGuid().ToString('N'))
$name = "Portis-$Version-windows-x86_64-portable.zip"
$package = Join-Path $OutDir $name

function Copy-Notices([string]$Source, [string]$Destination) {
    $notices = @(Get-ChildItem -LiteralPath $Source -File | Where-Object { $_.Name -match '^(LICENSE|LICENCE|COPYING|NOTICE|COPYRIGHT|PATENTS)([._-].*)?$' })
    if ($notices.Count) {
        New-Item -ItemType Directory -Path $Destination -Force | Out-Null
        $notices | Copy-Item -Destination $Destination
    }
}

New-Item -ItemType Directory -Path $stage,$OutDir -Force | Out-Null
Push-Location $root
try {
    $env:GOTOOLCHAIN = 'local'
    $env:GOWORK = 'off'
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & (Join-Path $PSScriptRoot 'prepare-fonts.ps1')

    Push-Location $frontend
    try {
        npm.cmd ci --no-audit --no-fund
        if ($LASTEXITCODE -ne 0) { throw 'npm ci failed.' }
        npm.cmd run build
        if ($LASTEXITCODE -ne 0) { throw 'Desktop frontend build failed.' }
        $npmPaths = @(npm.cmd ls --omit=dev --all --parseable)
        if ($LASTEXITCODE -ne 0) { throw 'Could not list the frontend dependencies.' }
    } finally { Pop-Location }

    go build -mod=readonly -trimpath -buildvcs=false -ldflags "-X main.version=$Version" -o (Join-Path $stage 'portis.exe') ./cmd/portis
    if ($LASTEXITCODE -ne 0) { throw 'Portis CLI build failed.' }
    go build -mod=readonly -tags 'desktop,production' -trimpath -buildvcs=false -ldflags "-H windowsgui -X main.version=$Version" -o (Join-Path $stage 'Portis Desktop.exe') ./cmd/portis-desktop
    if ($LASTEXITCODE -ne 0) { throw 'Portis Desktop build failed.' }

    Copy-Item -LiteralPath 'LICENSE','README.md','README.zh-CN.md','THIRD-PARTY.md' -Destination $stage
    Copy-Item -LiteralPath 'skills','assets' -Recurse -Destination $stage
    $third = Join-Path $stage 'licenses'
    New-Item -ItemType Directory -Path $third | Out-Null
    Copy-Item -LiteralPath (Join-Path $frontend 'public/fonts/harmonyos-license.txt') -Destination (Join-Path $third 'HarmonyOS-Sans.txt')
    $goRoot = go env GOROOT
    if ($LASTEXITCODE -ne 0) { throw 'Could not locate the Go license.' }
    Copy-Notices $goRoot (Join-Path $third 'go-runtime')
    $goMods = @(go list -mod=readonly -tags 'desktop,production' -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' ./cmd/portis ./cmd/portis-desktop)
    if ($LASTEXITCODE -ne 0) { throw 'Could not list the Go dependencies.' }
    foreach ($row in ($goMods | Where-Object { $_ } | Sort-Object -Unique)) {
        $module, $ver, $location = $row -split '\|', 3
        Copy-Notices $location (Join-Path $third ("go/" + $module + '@' + $ver))
    }
    foreach ($path in ($npmPaths | Where-Object { $_ -and $_ -ne $frontend } | Sort-Object -Unique)) {
        $metaPath = Join-Path $path 'package.json'
        if (Test-Path -LiteralPath $metaPath -PathType Leaf) {
            $module = [IO.File]::ReadAllText($metaPath) | ConvertFrom-Json
            Copy-Notices $path (Join-Path $third ("npm/" + $module.name + '@' + $module.version))
        }
    }

    Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $package -CompressionLevel Optimal -Force
    $hash = (Get-FileHash -LiteralPath $package -Algorithm SHA256).Hash.ToLowerInvariant()
    [IO.File]::WriteAllText((Join-Path $OutDir 'SHA256SUMS.txt'), "$hash  $name`n", [Text.UTF8Encoding]::new($false))
    "Package: $package"
} finally {
    Pop-Location
    Remove-Item -LiteralPath $stage -Recurse -Force
}
