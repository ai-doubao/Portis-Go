param(
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][string]$Payload,
    [Parameter(Mandatory)][string]$Work,
    [Parameter(Mandatory)][string]$Destination
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$cache = Join-Path $root '.cache/msi'
$installer = Join-Path $root 'installer'
$fonts = Join-Path $root 'cmd/portis-desktop/frontend/public/fonts'
$wixVersion = '5.0.2'
$sourceRevision = 'aa65968c419420d32e3e1b647aea0082f5ca5b78'
New-Item -ItemType Directory -Path $cache,$Work -Force | Out-Null
Add-Type -AssemblyName System.IO.Compression.FileSystem

function Get-VerifiedInput([string]$Name, [string]$Url, [string]$Hash) {
    $file = Join-Path $cache $Name
    if (!(Test-Path -LiteralPath $file -PathType Leaf)) {
        $pending = Join-Path $cache ([guid]::NewGuid().ToString('N') + '.tmp')
        try {
            curl.exe --silent --show-error --fail --location --proto '=https' --proto-redir '=https' --max-time 180 --output $pending $Url
            if ($LASTEXITCODE -ne 0 -or (Get-FileHash -LiteralPath $pending -Algorithm SHA256).Hash -cne $Hash) {
                throw "Could not verify $Name."
            }
            if (!(Test-Path -LiteralPath $file)) { Move-Item -LiteralPath $pending -Destination $file }
        } finally {
            if (Test-Path -LiteralPath $pending) { Remove-Item -LiteralPath $pending }
        }
    }
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -cne $Hash) {
        throw "Cached $Name has the wrong SHA-256. Remove it before rebuilding."
    }
    return $file
}

function Expand-Tool([string]$Id, [string]$Hash) {
    $name = "$Id.$wixVersion.nupkg"
    $file = Get-VerifiedInput $name "https://api.nuget.org/v3-flatcontainer/$Id/$wixVersion/$name" $Hash
    $directory = Join-Path $Work $Id
    [IO.Compression.ZipFile]::ExtractToDirectory($file, $directory)
    return $directory
}

$wix = Expand-Tool 'wix' 'F30EF0C74E2A986126539C5780BE93AC24E8136EAF723B1937B26272703AE173'
$dtf = Expand-Tool 'wixtoolset.dtf.windowsinstaller' '9AFBC9C8F0DD5BCB82F50055B5FEFF036E8BF28BD7F3FA8BD6442347B610CCA9'
$sfx = Expand-Tool 'wixtoolset.dtf.customaction' '0E0A762DB83E9DEA9AADB1C0EC3CB80A8757CEF1EFCA6D579682ABC2FA7D779A'
$source = Get-VerifiedInput 'wix-source-aa65968c.zip' "https://codeload.github.com/wixtoolset/wix/zip/$sourceRevision" 'AC593BF21864D9AD4B44720A702DAE3651A51D199CFD5AEE080AAA1286AB72F1'
$wixNotices = Join-Path $Payload 'licenses/wix-dtf'
New-Item -ItemType Directory -Path $wixNotices | Out-Null
Copy-Item -LiteralPath $source -Destination (Join-Path $wixNotices 'source.zip')
$sourceZip = [IO.Compression.ZipFile]::OpenRead($source)
try {
    $licenseEntry = $sourceZip.GetEntry("wix-$sourceRevision/LICENSE.TXT")
    [IO.Compression.ZipFileExtensions]::ExtractToFile($licenseEntry, (Join-Path $wixNotices 'LICENSE.txt'))
} finally { $sourceZip.Dispose() }

$framework = Join-Path $env:WINDIR 'Microsoft.NET/Framework64/v4.0.30319'
$dtfLibrary = Join-Path $dtf 'lib/net20/WixToolset.Dtf.WindowsInstaller.dll'
$managed = Join-Path $Work 'PortisSetup.Managed.dll'
$references = @('System.Xaml.dll','System.Windows.Forms.dll','WPF/WindowsBase.dll','WPF/PresentationCore.dll','WPF/PresentationFramework.dll') |
    ForEach-Object { '/reference:' + (Join-Path $framework $_) }
$code = @('EmbeddedUI.cs','SetupWindow.cs','SetupCopy.cs') | ForEach-Object { Join-Path $installer $_ }
& (Join-Path $framework 'csc.exe') /nologo /target:library /platform:x64 /optimize+ /codepage:65001 /utf8output "/out:$managed" "/reference:$dtfLibrary" @references @code
if ($LASTEXITCODE -ne 0) { throw 'Could not compile the Portis installer UI.' }

$uiDll = Join-Path $Work 'PortisSetup.dll'
$support = @(
    $dtfLibrary
    (Join-Path $installer 'EmbeddedUI.config')
    (Join-Path $fonts 'harmonyos-sans.ttf')
    (Join-Path $fonts 'harmonyos-sans-sc.ttf')
    (Join-Path $Payload 'LICENSE')
)
& (Join-Path $sfx 'tools/WixToolset.Dtf.MakeSfxCA.exe') $uiDll (Join-Path $sfx 'tools/x64/SfxCA.dll') $managed @support
if ($LASTEXITCODE -ne 0) { throw 'Could not embed the Portis installer UI.' }

# Each directory has its own per-user registry key path and empty-folder removal rule.
[xml]$manifest = '<Wix xmlns="http://wixtoolset.org/schemas/v4/wxs"><Fragment><DirectoryRef Id="INSTALLFOLDER" /><ComponentGroup Id="Payload" /></Fragment></Wix>'
$hasher = [Security.Cryptography.SHA256]::Create()
function New-Element([Xml.XmlElement]$Parent, [string]$Name, [System.Collections.IDictionary]$Attributes) {
    $node = $manifest.CreateElement($Name, $Parent.NamespaceURI)
    foreach ($key in $Attributes.Keys) { $node.SetAttribute($key, $Attributes[$key]) }
    $null = $Parent.AppendChild($node)
    return ,$node
}
function Get-PathId([string]$Path) {
    $bytes = $hasher.ComputeHash([Text.Encoding]::UTF8.GetBytes($Path.ToLowerInvariant()))
    return [BitConverter]::ToString($bytes).Replace('-', '').Substring(0, 32)
}
function Add-PayloadDirectory([string]$Path, [string]$Relative, [Xml.XmlElement]$Parent) {
    $dirId = Get-PathId "Portis/windows/$Relative"
    $component = New-Element $Parent 'Component' ([ordered]@{
        Id="Files$dirId"; Guid=([guid]::ParseExact($dirId, 'N').ToString('B'))
    })
    $null = New-Element $component 'RegistryValue' ([ordered]@{
        Root='HKCU'; Key='Software\Portis\Installer\Payload'; Name=$dirId; Type='integer'; Value='1'; KeyPath='yes'
    })
    $null = New-Element $component 'RemoveFolder' ([ordered]@{Id="Remove$dirId"; On='uninstall'})
    $null = New-Element $manifest.Wix.Fragment.ComponentGroup 'ComponentRef' ([ordered]@{Id="Files$dirId"})
    foreach ($file in (Get-ChildItem -LiteralPath $Path -File | Sort-Object Name)) {
        $id = 'File' + (Get-PathId "$Relative/$($file.Name)")
        if (!$Relative -and $file.Name -ceq 'Portis Desktop.exe') { $id = 'PortisDesktop' }
        $null = New-Element $component 'File' ([ordered]@{Id=$id; Source=$file.FullName; Name=$file.Name})
    }
    foreach ($dir in (Get-ChildItem -LiteralPath $Path -Directory | Sort-Object Name)) {
        $child = "$Relative/$($dir.Name)"
        $parentDir = New-Element $Parent 'Directory' ([ordered]@{Id=('Dir' + (Get-PathId $child)); Name=$dir.Name})
        Add-PayloadDirectory $dir.FullName $child $parentDir
    }
}

$files = Join-Path $Work 'payload.wxs'
try {
    Add-PayloadDirectory $Payload '' $manifest.Wix.Fragment.DirectoryRef
    $manifest.Save($files)
} finally { $hasher.Dispose() }

# MSI's 8/8/16-bit fields preserve the order of all 1,000^3 public version numbers.
$major, $minor, $patch = $Version.Split('.') | ForEach-Object { [int]$_ }
$order = $major * 1000000 + $minor * 1000 + $patch
$msiVersion = '{0}.{1}.{2}' -f ($order -shr 24), (($order -shr 16) -band 255), ($order -band 65535)
$productCode = '35D476B0-FE27-46B1-95E7-{0:000}{1:000}{2:000}453' -f $major, $minor, $patch
& dotnet --roll-forward Major (Join-Path $wix 'tools/net6.0/any/wix.dll') build -arch x64 -pdbtype none `
    -d "Version=$Version" -d "MsiVersion=$msiVersion" -d "ProductCode=$productCode" -d "EmbeddedUI=$uiDll" `
    -o $Destination (Join-Path $installer 'Portis.wxs') $files
if ($LASTEXITCODE -ne 0) { throw 'Could not build the Windows x64 MSI.' }
