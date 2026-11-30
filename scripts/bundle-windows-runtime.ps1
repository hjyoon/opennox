param (
    [Parameter(Mandatory)]
    [string]$ProductDirectory,
    [Parameter(Mandatory)]
    [string]$ToolchainDirectory,
    [switch]$PureGoProducts
)

$ErrorActionPreference = 'Stop'
$bin = Join-Path $ToolchainDirectory 'bin'
$objdump = Join-Path $bin 'llvm-objdump.exe'
$pending = [Collections.Generic.Queue[string]]::new()
$included = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)

function Add-RuntimeLibrary([string]$Name) {
    if (!$included.Add($Name)) {
        return
    }
    $destination = Join-Path $ProductDirectory $Name
    if (!(Test-Path -LiteralPath $destination -PathType Leaf)) {
        $source = Join-Path $bin $Name
        if (!(Test-Path -LiteralPath $source -PathType Leaf)) {
            return
        }
        Copy-Item -LiteralPath $source -Destination $destination
        Write-Host "Bundled $Name"
    }
    $pending.Enqueue($destination)
}

foreach ($product in (Get-ChildItem -LiteralPath $ProductDirectory -Filter 'opennox*.exe' -File)) {
    $pending.Enqueue($product.FullName)
}

if ($PureGoProducts) {
    foreach ($name in @('SDL2.dll', 'libopenal-1.dll')) {
        Add-RuntimeLibrary $name
        if (!(Test-Path -LiteralPath (Join-Path $ProductDirectory $name) -PathType Leaf)) {
            throw "$name is required by the OpenNox client"
        }
    }
}

# sdl2-compat loads this dependency at runtime, outside the PE import table.
Add-RuntimeLibrary 'SDL3.dll'
if (!(Test-Path -LiteralPath (Join-Path $ProductDirectory 'SDL3.dll') -PathType Leaf)) {
    throw 'SDL3.dll is required by the Windows SDL2 compatibility layer'
}
while ($pending.Count) {
    $file = $pending.Dequeue()
    Write-Host "Reading imports from $(Split-Path -Leaf $file)"
    $imports = & $objdump -p $file
    if ($LASTEXITCODE -ne 0) {
        throw "Could not read imports from $file (exit $LASTEXITCODE)"
    }
    foreach ($entry in $imports | Select-String '^\s+DLL Name:\s+(\S+)') {
        Add-RuntimeLibrary ($entry.Matches[0].Groups[1].Value)
    }
}
