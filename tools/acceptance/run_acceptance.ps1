# Run the pcm-lint CLI acceptance suite against one executable.
#
# Usage: pwsh run_acceptance.ps1 -ExePath C:\path\to\pcm-lint.exe [-ExpectVersion dev]
#        (works in Windows PowerShell 5.1 and PowerShell 7+)
#
# Stages fixtures into a temporary run directory, executes each manifest case,
# and compares exit status, stdout, and stderr exactly. Prints one PASS/FAIL
# line per case, then a summary. Exits 0 only when every case passes.

param(
    [Parameter(Mandatory = $true)][string]$ExePath,
    [string]$ManifestPath,
    # The version the executable reports: its release tag, or dev unstamped.
    [string]$ExpectVersion = "dev"
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = "Stop"

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
if (-not $ManifestPath) { $ManifestPath = Join-Path $here "manifest.json" }
$exe = (Resolve-Path $ExePath).Path
$manifest = [IO.File]::ReadAllText($ManifestPath, [Text.UTF8Encoding]::new($false)) |
    ConvertFrom-Json

# Render a value the way the recorded verification logs quote strings.
function Format-Quoted([string]$Value) {
    $escaped = $Value.Replace("\", "\\").Replace("`n", "\n").Replace("`r", "\r").Replace('"', '\"')
    return '"' + $escaped + '"'
}

function Quote-Argument([string]$Value) {
    if ($Value -match '^[A-Za-z0-9_./\\:=-]+$') { return $Value }
    $escaped = $Value.Replace('"', '\"')
    return '"' + $escaped + '"'
}

$passed = 0
$failed = 0
$runDir = Join-Path ([IO.Path]::GetTempPath()) ("pcm-accept-" + [IO.Path]::GetRandomFileName())
try {
    New-Item -ItemType Directory -Path $runDir | Out-Null
    foreach ($case in $manifest.cases) {
        if (Test-Path $runDir) { Remove-Item -Recurse -Force $runDir }
        New-Item -ItemType Directory -Path $runDir | Out-Null

        # Stage the root fixtures, then any named subfolder's files flat.
        Copy-Item -Recurse -Force (Join-Path $here "fixtures\*") $runDir
        if ($case.PSObject.Properties["stage"]) {
            Copy-Item -Force (Join-Path $here ("fixtures\" + $case.stage + "\*")) $runDir
        }

        $subs = @{ "{run_dir}" = $runDir; "{p}" = [IO.Path]::DirectorySeparatorChar; "{version}" = $ExpectVersion }
        $argList = @()
        foreach ($arg in $case.args) {
            $text = [string]$arg
            foreach ($key in $subs.Keys) { $text = $text.Replace($key, $subs[$key]) }
            $argList += $text
        }
        $arguments = ($argList | ForEach-Object { Quote-Argument $_ }) -join " "

        $psi = New-Object System.Diagnostics.ProcessStartInfo
        $psi.FileName = $exe
        $psi.Arguments = $arguments
        $psi.WorkingDirectory = $runDir
        $psi.UseShellExecute = $false
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $psi.StandardOutputEncoding = [Text.UTF8Encoding]::new($false)
        $psi.StandardErrorEncoding = [Text.UTF8Encoding]::new($false)
        $process = [System.Diagnostics.Process]::Start($psi)
        $stdout = $process.StandardOutput.ReadToEnd()
        $stderr = $process.StandardError.ReadToEnd()
        $process.WaitForExit()

        $expected = @{}
        foreach ($property in $case.expect.PSObject.Properties) {
            $expected[$property.Name] = [string]$property.Value
        }
        $onWindows = [System.Environment]::OSVersion.Platform -eq [System.PlatformID]::Win32NT
        $overrideName = if ($onWindows) { "expect_windows" } else { "expect_linux" }
        if ($case.PSObject.Properties[$overrideName]) {
            foreach ($property in $case.PSObject.Properties[$overrideName].Value.PSObject.Properties) {
                $expected[$property.Name] = [string]$property.Value
            }
        }
        foreach ($key in @("stdout", "stderr")) {
            foreach ($placeholder in $subs.Keys) { $expected[$key] = $expected[$key].Replace($placeholder, $subs[$placeholder]) }
        }

        $actual = @{ exit = $process.ExitCode; stdout = $stdout; stderr = $stderr }
        if ($actual.exit -eq $expected["exit"] -and
            $actual.stdout -eq $expected["stdout"] -and
            $actual.stderr -eq $expected["stderr"]) {
            $passed++
            Write-Output ("PASS {0}: exit {1}, stdout {2}, stderr {3}" -f `
                $case.name, $actual.exit, (Format-Quoted $actual.stdout), (Format-Quoted $actual.stderr))
        }
        else {
            $failed++
            Write-Output ("FAIL {0}:" -f $case.name)
            if ($actual.exit -ne $expected["exit"]) {
                Write-Output ("  exit: expected {0}, actual {1}" -f $expected["exit"], $actual.exit)
            }
            foreach ($key in @("stdout", "stderr")) {
                if ($actual[$key] -ne $expected[$key]) {
                    Write-Output ("  {0}: expected {1}" -f $key, (Format-Quoted $expected[$key]))
                    Write-Output ("  {0}: actual   {1}" -f $key, (Format-Quoted $actual[$key]))
                }
            }
        }
    }
}
finally {
    if (Test-Path $runDir) { Remove-Item -Recurse -Force $runDir }
}

$hash = (Get-FileHash -Algorithm SHA256 $exe).Hash
Write-Output ("PowerShell {0} on {1}" -f $PSVersionTable.PSVersion, [System.Environment]::OSVersion.VersionString)
Write-Output ("Hash : {0}" -f $hash)
Write-Output ("Passed {0} CLI cases." -f $passed)
if ($failed -gt 0) {
    Write-Output ("FAILED {0} CLI cases." -f $failed)
    Write-Output "FINAL PCM LINT ACCEPTANCE: FAIL"
    exit 1
}
Write-Output "FINAL PCM LINT ACCEPTANCE: PASS"
exit 0
