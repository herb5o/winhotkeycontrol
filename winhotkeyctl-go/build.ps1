# Prefer the shared DevEnv toolchain; otherwise use installed tools on PATH.
param([string]$WailsPath, [string]$GoPath)

$ErrorActionPreference = 'Stop'

function Invoke-Checked {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Program $($Arguments -join ' ') failed (exit $LASTEXITCODE)."
    }
}

if ($env:OS -ne 'Windows_NT') { throw 'Build winhotkeyctl.exe on Windows.' }
$devEnv = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'DevEnv'

function Resolve-Tool {
    param([string]$ExplicitPath, [string]$SharedPath, [string]$Name)
    if ($ExplicitPath) { return (Resolve-Path -LiteralPath $ExplicitPath).Path }
    if (Test-Path -LiteralPath $SharedPath -PathType Leaf) { return $SharedPath }
    $command = Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if (!$command) { throw "Cannot find $Name in DevEnv or PATH. Expected: $SharedPath" }
    return $command.Source
}

$go = Resolve-Tool $GoPath (Join-Path $devEnv 'go/1.27.4/bin/go.exe') 'go.exe'
$npm = Resolve-Tool '' (Join-Path $devEnv 'environments/npm.cmd') 'npm.cmd'
$WailsPath = Resolve-Tool $WailsPath (Join-Path $devEnv 'wails/2.17.1/wails.exe') 'wails.exe'
$oldPath = $env:Path

Push-Location -LiteralPath $PSScriptRoot
try {
    # Only affect child processes of this build, not Windows user/system PATH.
    $env:Path = "$(Split-Path -Parent $go);$(Split-Path -Parent $npm);$oldPath"

    Invoke-Checked $WailsPath @('generate', 'module', '-compiler', $go)
    Push-Location -LiteralPath 'frontend'
    try {
        Invoke-Checked $npm @('ci')
        Invoke-Checked $npm @('test')
        Invoke-Checked $npm @('run', 'build')
    } finally {
        Pop-Location
    }

    Invoke-Checked $go @('test', './...')
    # Bindings and the production frontend were generated above, before testing.
    Invoke-Checked $WailsPath @('build', '-clean', '-skipbindings', '-s', '-ldflags', '-s -w', '-compiler', $go)

    $binary = Get-Item -LiteralPath 'build/bin/winhotkeyctl.exe'
    $hash = (Get-FileHash -LiteralPath $binary.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
    [System.IO.File]::WriteAllText(($binary.FullName + '.sha256'), "$hash  $($binary.Name)`n", [System.Text.Encoding]::ASCII)
    Write-Output "Built $($binary.FullName) (SHA256 $hash)"
} finally {
    $env:Path = $oldPath
    Pop-Location
}
