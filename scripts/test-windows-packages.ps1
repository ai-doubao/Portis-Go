param(
    [string]$PackageDirectory,
    [string]$Version
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (!$PackageDirectory) { $PackageDirectory = Join-Path $root 'dist' }
if (!$Version) { $Version = [IO.File]::ReadAllText((Join-Path $root 'VERSION')).Trim() }
$names = @("Portis-$Version-windows-x86_64-portable.zip", "Portis-$Version-windows-x86_64-installer.msi")
$checksum = Join-Path $PackageDirectory 'SHA256SUMS.txt'
$lines = [IO.File]::ReadAllLines($checksum)
if ($lines.Count -ne $names.Count) { throw 'Expected one checksum for each Windows package.' }
foreach ($name in $names) {
    $hash = (Get-FileHash -LiteralPath (Join-Path $PackageDirectory $name) -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($lines -cnotcontains "$hash  $name") { throw "Wrong package checksum for $name." }
}

$installer = Join-Path (Resolve-Path -LiteralPath $PackageDirectory).Path $names[1]
$windowsInstaller = New-Object -ComObject WindowsInstaller.Installer
$database = $windowsInstaller.OpenDatabase($installer, 0)
$summary = $database.SummaryInformation(0)
if ($summary.Property(7) -cnotlike 'x64;*') { throw 'The MSI architecture is not x64.' }
$view = $database.OpenView('SELECT `Value` FROM `Property` WHERE `Property` = ''PORTISVERSION''')
$view.Execute()
if ($view.Fetch().StringData(1) -cne $Version) { throw 'The MSI public version does not match.' }
$view.Close()
$view = $database.OpenView('SELECT `FileName`, `Attributes` FROM `MsiEmbeddedUI`')
$view.Execute()
$ui = $view.Fetch()
if ($ui.StringData(1) -cne 'PortisSetup.dll' -or ($ui.IntegerData(2) -band 1) -ne 1) { throw 'The custom MSI UI is missing.' }
$view.Close()

$scratch = Join-Path ([IO.Path]::GetTempPath()) ('portis-package-test-' + [guid]::NewGuid().ToString('N'))
$portable = Join-Path $scratch 'Portable Client'
# Keep the script compatible with Windows PowerShell 5.1 without relying on its source encoding.
$installed = Join-Path $scratch ('Portis Test ' + [string][char]0x7814 + [char]0x53D1)
$settingsKey = 'HKCU:\Software\Portis\Installer'
$startMenu = Join-Path ([Environment]::GetFolderPath([Environment+SpecialFolder]::Programs)) 'Portis.lnk'
if ((Test-Path -LiteralPath $settingsKey) -or (Test-Path -LiteralPath $startMenu)) {
    throw 'The package test requires a Windows profile without an existing Portis MSI installation.'
}

function Test-Client([string]$Folder) {
    $cli = Join-Path $Folder 'portis.exe'
    $actual = & $cli --version
    if ($LASTEXITCODE -ne 0 -or $actual -cne $Version) { throw 'Wrong CLI version.' }
    $result = & $cli preview '[remote ssh][dev01] pwd'
    if ($LASTEXITCODE -ne 0 -or $result -cne '{"host":"dev01","command":"pwd"}') { throw 'Wrong CLI preview.' }
    foreach ($file in @('portis.exe','Portis Desktop.exe')) {
        $binary = [IO.File]::ReadAllBytes((Join-Path $Folder $file))
        $header = [BitConverter]::ToInt32($binary, 60)
        if ([BitConverter]::ToUInt32($binary, $header) -ne 0x4550 -or [BitConverter]::ToUInt16($binary, $header + 4) -ne 0x8664) {
            throw "Unexpected executable architecture: $file."
        }
    }
}

Add-Type @'
using System;
using System.Runtime.InteropServices;
using System.Runtime.InteropServices.ComTypes;
using System.Text;

public static class PortisShortcut
{
    [ComImport, Guid("000214F9-0000-0000-C000-000000000046")]
    [InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    private interface IShellLinkW
    {
        [PreserveSig]
        int GetPath([Out, MarshalAs(UnmanagedType.LPWStr)] StringBuilder path, int length, IntPtr findData, uint flags);
    }

    public static string ReadTarget(string shortcut)
    {
        var type = Type.GetTypeFromCLSID(new Guid("00021401-0000-0000-C000-000000000046"));
        var link = Activator.CreateInstance(type);
        try
        {
            ((IPersistFile)link).Load(shortcut, 0);
            var path = new StringBuilder(32768);
            int result = ((IShellLinkW)link).GetPath(path, path.Capacity, IntPtr.Zero, 4);
            Marshal.ThrowExceptionForHR(result);
            return Environment.ExpandEnvironmentVariables(path.ToString());
        }
        finally { Marshal.ReleaseComObject(link); }
    }
}
'@

function Invoke-Msi([string]$Operation, [string[]]$Extra) {
    $log = Join-Path $scratch ($Operation.TrimStart('/') + '.log')
    $msiexec = Join-Path $env:WINDIR 'System32/msiexec.exe'
    $arguments = @($Operation, ('"' + $installer + '"'), '/qn', '/norestart', '/l*v', ('"' + $log + '"'))
    if ($Extra) { $arguments += $Extra }
    $process = Start-Process -FilePath $msiexec -ArgumentList $arguments -Wait -PassThru
    if ($process.ExitCode -ne 0) {
        if (Test-Path -LiteralPath $log) { Get-Content -LiteralPath $log -Tail 25 | Write-Host }
        throw "Windows Installer $Operation exited with $($process.ExitCode)."
    }
}

New-Item -ItemType Directory -Path $scratch | Out-Null
try {
    Expand-Archive -LiteralPath (Join-Path $PackageDirectory $names[0]) -DestinationPath $portable
    Test-Client $portable
    if (Test-Path -LiteralPath $settingsKey) { throw 'Portable preview registered an MSI installation.' }

    Invoke-Msi '/i' @('INSTALLFOLDER="' + $installed + '"')
    Test-Client $installed
    $path = (Get-ItemProperty -LiteralPath $settingsKey).InstallFolder.TrimEnd('\')
    if ($path -cne $installed) { throw 'Windows Installer used the wrong directory.' }
    if (!(Test-Path -LiteralPath $startMenu -PathType Leaf)) { throw 'Portis Start menu shortcut is missing.' }
    # Read the Unicode link target without the legacy WScript ANSI conversion.
    $target = [PortisShortcut]::ReadTarget($startMenu)
    $desktop = Join-Path $installed 'Portis Desktop.exe'
    if ($target -ne $desktop) {
        $testTarget = $target.Replace($scratch, '[test directory]')
        throw "The Start menu shortcut has an unexpected target: $testTarget"
    }
    foreach ($file in @('portis.exe','Portis Desktop.exe','VERSION','LICENSE','skills/portis/SKILL.md','assets/licenses/NotoSansSC-OFL.txt')) {
        $portableHash = (Get-FileHash -LiteralPath (Join-Path $portable $file)).Hash
        $installedHash = (Get-FileHash -LiteralPath (Join-Path $installed $file)).Hash
        if ($portableHash -cne $installedHash) { throw "The ZIP and MSI payloads differ at $file." }
    }
    if (!(Test-Path -LiteralPath (Join-Path $installed 'licenses/wix-dtf/source.zip') -PathType Leaf)) {
        throw 'The corresponding source for the MSI UI support library is missing.'
    }
    $keep = Join-Path $installed 'keep.txt'
    New-Item -ItemType File -Path $keep | Out-Null
    Invoke-Msi '/x'
    $remaining = @('Portis Desktop.exe','portis.exe') | Where-Object { Test-Path -LiteralPath (Join-Path $installed $_) }
    if (Test-Path -LiteralPath $startMenu) { $remaining += 'Start menu shortcut' }
    if (Test-Path -LiteralPath $settingsKey) { $remaining += 'installer registry key' }
    if ($remaining) { throw ('MSI uninstall left ' + ($remaining -join ', ') + '.') }
    if (!(Test-Path -LiteralPath $keep -PathType Leaf)) { throw 'MSI uninstall removed an unrelated file.' }
    'Verified Windows x64 portable archive, embedded MSI UI, silent installation and uninstallation.'
} finally {
    if (Test-Path -LiteralPath $settingsKey) {
        $location = (Get-ItemProperty -LiteralPath $settingsKey).InstallFolder
        if ($location -and $location.TrimEnd('\') -ceq $installed) { Invoke-Msi '/x' }
    }
    Remove-Item -LiteralPath $scratch -Recurse -Force
}
