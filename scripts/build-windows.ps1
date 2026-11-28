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
$work = Join-Path ([IO.Path]::GetTempPath()) ('portis-build-' + [guid]::NewGuid().ToString('N'))
$stage = Join-Path $work 'payload'
$packages = Join-Path $work 'packages'
$zipName = "Portis-$Version-windows-x86_64-portable.zip"
$msiName = "Portis-$Version-windows-x86_64-installer.msi"

function Copy-Notices([string]$Source, [string]$Destination) {
    $notices = @(Get-ChildItem -LiteralPath $Source -File | Where-Object { $_.Name -match '^(LICENSE|LICENCE|COPYING|NOTICE|COPYRIGHT|PATENTS)([._-].*)?$' })
    if ($notices.Count) {
        New-Item -ItemType Directory -Path $Destination -Force | Out-Null
        $notices | Copy-Item -Destination $Destination
    }
}

New-Item -ItemType Directory -Path $stage,$packages,$OutDir -Force | Out-Null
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
    [IO.File]::WriteAllText((Join-Path $stage 'VERSION'), "$Version`n", [Text.UTF8Encoding]::new($false))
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

    Compress-Archive -Path (Join-Path $stage '*') -DestinationPath (Join-Path $packages $zipName) -CompressionLevel Optimal
    & (Join-Path $PSScriptRoot 'build-installer.ps1') -Version $Version -Payload $stage `
        -Work (Join-Path $work 'msi') -Destination (Join-Path $packages $msiName)

    $hashes = foreach ($name in @($zipName, $msiName)) {
        $hash = (Get-FileHash -LiteralPath (Join-Path $packages $name) -Algorithm SHA256).Hash.ToLowerInvariant()
        "$hash  $name"
    }
    foreach ($name in @($zipName, $msiName)) {
        $destination = Join-Path $OutDir $name
        Move-Item -LiteralPath (Join-Path $packages $name) -Destination $destination -Force
        "Package: $destination"
    }
    [IO.File]::WriteAllText((Join-Path $OutDir 'SHA256SUMS.txt'), ($hashes -join "`n") + "`n", [Text.UTF8Encoding]::new($false))
} finally {
    Pop-Location
    Remove-Item -LiteralPath $work -Recurse -Force
}
