#requires -Version 5.1
# Dev tasks for go-deploy-utility. Behaviourally identical to dev.sh -- same
# task names, same gating, same footer format.
#
# go-deploy-utility is a Go library (init-devops library shape): it ships no
# image and no binaries, so build is a compile check that writes nothing, and
# the Docker tasks (image, up, down) do not apply and are omitted.
[CmdletBinding()]
param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Tasks)

$ErrorActionPreference = 'Continue'
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RepoRoot  = Split-Path -Parent $ScriptDir
$LogDir    = Join-Path $ScriptDir 'logs'
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null
Set-Location $RepoRoot
$env:NO_COLOR = '1'

# The example tool is a module of its own, so `./...` stops at its go.mod. build, vet, test
# and scan also run inside it with `go -C`, each in the same task and log; cov stays on the
# root module, whose total is the floor.
$ExampleDir = 'examples/minitool'

# --- output helpers ---------------------------------------------------------
function Step { param($m) Write-Host "==> $m" -ForegroundColor Cyan }
function Ok   { param($m) Write-Host "ok: $m"    -ForegroundColor Green }
function Warn { param($m) Write-Host "warn: $m"  -ForegroundColor Yellow }
function Die  { param($m) Write-Host "error: $m" -ForegroundColor Red; exit 1 }

# Invariant culture (':' is culture-bound) and an offset with no colon, matching
# dev.sh's `date +%z` (+0800, not +08:00) so both scripts write byte-identical
# footer shapes.
function Get-Now {
  $d = Get-Date
  $inv = [System.Globalization.CultureInfo]::InvariantCulture
  '{0}{1}' -f $d.ToString('yyyy-MM-ddTHH:mm:ss', $inv), ($d.ToString('zzz', $inv) -replace ':', '')
}
function Get-Log { param($Task) Join-Path $LogDir "$Task.log" }

function Start-TaskLog {
  param($Task)
  Set-Content -Path (Get-Log $Task) -Encoding utf8 `
    -Value ("=== {0} | {1} ===" -f (Get-Now), $Task)
}

function Write-Finish {
  param([string]$Task, [int]$Code, [int]$Seconds)
  $status = if ($Code -eq 0) { 'OK' } else { "FAILED (exit $Code)" }
  $line = '{0} | {1} | {2}s | {3}' -f (Get-Now), $Task, $Seconds, $status
  # Add-Content, never Tee-Object: Tee doubles lines and writes UTF-16.
  Add-Content -Path (Get-Log $Task) -Value $line -Encoding utf8
  Write-Host $line
}

# Capture once, write once. "$_" flattens stderr ErrorRecords; -Width stops
# column wrap; the CSI strip keeps the file readable plain text.
function Invoke-Logged {
  # NB: $CmdArgs, not $Args -- $Args is a PowerShell automatic variable, so a
  # param named $Args binds empty and `& $Exe @Args` runs $Exe with no args.
  param([string]$Task, [string]$Exe, [string[]]$CmdArgs)
  $out = (& $Exe @CmdArgs 2>&1 | ForEach-Object { "$_" } | Out-String -Width 4096)
  $code = $LASTEXITCODE
  $out = $out -replace "\x1b\[[0-9;?]*[a-zA-Z]", ""
  Add-Content -Path (Get-Log $Task) -Value $out -Encoding utf8
  Write-Host $out
  return $code
}

# --- tasks ------------------------------------------------------------------
# PowerShell returns EVERY uncaptured pipeline value, not just `return`: a bare
# external command inside a task turns $code into an array. Route commands
# through Invoke-Logged, or pipe anything you don't return to Out-Null.

# A library has nothing to ship, so build compiles every package and writes
# nothing: no dist, no version stamp, and TARGET_OS/TARGET_ARCH are ignored.
# One line to the task's log and the console.
function Write-TaskLog {
  param([string]$Task, [string]$Text)
  Add-Content -Path (Get-Log $Task) -Value $Text -Encoding utf8
  Write-Host $Text
}

# The example is built after the module, and both always run.
function Task-build {
  $code = Invoke-Logged 'build' 'go' @('build','./...')
  $ex = Invoke-Logged 'build' 'go' @('-C',$ExampleDir,'build','-o','NUL','./...')
  if ($ex -ne 0) { $code = $ex }
  return $code
}

# Static analysis, plus a formatting CHECK. `gofmt -l` only LISTS unformatted
# files -- it never writes -- so drift is REPORTED here, never silently fixed:
# a gate that repairs what it is measuring proves nothing. vet and the format
# check both always run and both report, so one pass shows every problem
# instead of hiding vet errors behind a formatting failure.
function Task-vet {
  $code = Invoke-Logged 'vet' 'go' @('vet','./...')
  $ex = Invoke-Logged 'vet' 'go' @('-C',$ExampleDir,'vet','./...')
  if ($ex -ne 0) { $code = $ex }
  # The selected toolchain's own gofmt, not whichever one is first on PATH.
  $goroot = "$(& go env GOROOT)".Trim()
  $gofmt = Join-Path $goroot 'bin/gofmt.exe'
  if (-not (Test-Path $gofmt)) { $gofmt = Join-Path $goroot 'bin/gofmt' }
  if (-not (Test-Path $gofmt)) {
    $msg = "gofmt not found under ${goroot}: it ships with the Go toolchain, so this is a broken install"
    Add-Content -Path (Get-Log 'vet') -Value $msg -Encoding utf8
    Write-Host $msg
    return 1
  }
  $unformatted = @(& $gofmt -l . | Where-Object { "$_" -ne '' })
  if ($unformatted.Count -gt 0) {
    $msg = "gofmt: these files are not formatted:`n" + ($unformatted -join "`n") +
           "`nfix with: gofmt -w " + ($unformatted -join ' ')
    Add-Content -Path (Get-Log 'vet') -Value $msg -Encoding utf8
    Write-Host $msg
    if ($code -eq 0) { $code = 1 }
  }
  return $code
}

# Get-RaceMode <task> -- the race detector needs cgo, so a C compiler. 'on' when
# gcc is on PATH, 'off' when it is not (said in the log), 'fail' when it is not
# and CI is set: CI must not pass without the detector.
function Get-RaceMode {
  param([string]$Task)
  if (Get-Command gcc -ErrorAction SilentlyContinue) {
    Write-TaskLog $Task 'race: on (CGO_ENABLED=1)'
    return 'on'
  }
  if ($env:CI) {
    Write-TaskLog $Task "error: ${Task}: no gcc on PATH, and CI must run the race detector"
    return 'fail'
  }
  Write-TaskLog $Task 'race: off, no gcc on PATH'
  return 'off'
}

# go test with CGO_ENABLED=1 for the length of the call when the race detector is on.
function Invoke-GoTest {
  param([string]$Task, [string]$Mode, [string[]]$GoArgs)
  $prev = $env:CGO_ENABLED
  try {
    if ($Mode -eq 'on') { $env:CGO_ENABLED = '1' }
    return (Invoke-Logged $Task 'go' $GoArgs)
  } finally {
    $env:CGO_ENABLED = $prev
  }
}

# When cov is queued in this invocation ($CovQueued, set in the dispatch below)
# test skips the root suite cov runs with coverage on, so `all cov` runs it once; a
# failure in it still fails the run, in cov. The example is not part of cov, so its
# suite always runs here, after the root one.
function Task-test {
  $mode = Get-RaceMode 'test'
  if ($mode -eq 'fail') { return 1 }
  $testArgs = @('test')
  if ($mode -eq 'on') { $testArgs += '-race' }
  $testArgs += @('-count=1','./...')
  $code = 0
  if ($CovQueued) { Write-TaskLog 'test' 'suite: root skipped here, cov runs it' }
  else { $code = Invoke-GoTest 'test' $mode $testArgs }
  $ex = Invoke-GoTest 'test' $mode (@('-C',$ExampleDir) + $testArgs)
  if ($ex -ne 0) { $code = $ex }
  return $code
}

# Get-CovFloor -- the floor in logs/cov.log: the last total a passing run recorded
# (`floor: N% (...)`), else the last `go tool cover` total line. $null when there
# is no log. Read in the dispatch, before Start-TaskLog truncates the file.
function Get-CovFloor {
  $f = Get-Log 'cov'
  if (-not (Test-Path $f)) { return $null }
  $lines = @(Get-Content -Path $f)
  foreach ($pat in @('^floor: ([0-9.]+)%', '^total:.*\s([0-9.]+)%$')) {
    $hit = @($lines | Where-Object { $_ -cmatch $pat })
    if ($hit.Count -gt 0) { [void]($hit[-1] -cmatch $pat); return $Matches[1] }
  }
  return $null
}

# Coverage profile -> HTML, and PRINT the total so the footer captures it. The
# floor is the last total a PASSING run recorded in logs/cov.log (local only -- CI
# is a fresh checkout with no prior log). Each run first writes the floor it
# inherited, and writes its own total as the new floor only when it passed and did
# not fall below the inherited one, so a failed, interrupted or lower run never
# lowers the bar. An intended drop is stated in the change and cov.log deleted.
# -coverpkg credits cross-package execution, so a package exercised through
# another one's tests still counts. Under the race detector, atomic mode.
function Task-cov {
  if ($CovFloor) { Write-TaskLog 'cov' "floor: $CovFloor% (inherited)" }
  $mode = Get-RaceMode 'cov'
  if ($mode -eq 'fail') { return 1 }
  $covArgs = @('test')
  if ($mode -eq 'on') { $covArgs += @('-race','-covermode=atomic') }
  $covArgs += @('-coverpkg=./...','-coverprofile=coverage.out','-count=1','./...')
  $code = Invoke-GoTest 'cov' $mode $covArgs
  if ($code -ne 0) { return $code }
  & go tool cover "-html=coverage.out" -o coverage.html | Out-Null
  if ($LASTEXITCODE -ne 0) { return $LASTEXITCODE }
  $total = (& go tool cover "-func=coverage.out" | Select-Object -Last 1)
  if ($LASTEXITCODE -ne 0) { return $LASTEXITCODE }
  Write-TaskLog 'cov' $total
  $pct = ("$total" -split '\s+')[-1].TrimEnd('%')
  $inv = [System.Globalization.CultureInfo]::InvariantCulture
  if ($CovFloor -and ([double]::Parse($pct, $inv) -lt [double]::Parse($CovFloor, $inv))) {
    Write-TaskLog 'cov' "warn: total $pct% is below the floor $CovFloor%; not recorded"
    Warn 'coverage fell below the floor'
    return 0
  }
  Write-TaskLog 'cov' "floor: $pct% (recorded)"
  return 0
}

# One task, every applicable check. A library ships no image, so this is the Go
# scan alone. govulncheck reports only vulns reachable from called code, and
# any finding fails the run, because it cannot tell fixable from unfixable. That
# is a known gap against the contract's "unfixable warns" rule, accepted while
# the module depends on the standard library alone, where a toolchain bump fixes.
# NOT `go run ...@version`: that form ignores this go.mod and its toolchain
# pin. `go tool` builds the scanner in this module, at the version go.mod pins. The
# example module carries its own tool line at the same version, since `go tool` resolves
# a tool from the module it runs in.
function Task-scan {
  $code = Invoke-Logged 'scan' 'go' @('tool','govulncheck','./...')
  $ex = Invoke-Logged 'scan' 'go' @('-C',$ExampleDir,'tool','govulncheck','./...')
  if ($ex -ne 0) { $code = $ex }
  return $code
}

# Local only: the graph is a developer artifact, not a CI output.
function Task-graphify {
  if ($env:CI) { Warn 'graphify is local-only; skipping in CI'; return 0 }
  if (-not (Get-Command graphify -ErrorAction SilentlyContinue)) {
    Warn 'graphify not on PATH; skipping'; return 0
  }
  return (Invoke-Logged 'graphify' 'graphify' @('update','.'))
}

# --- dispatch ---------------------------------------------------------------
$All  = @('build','vet','test')
$Full = @('build','vet','test','cov','scan','graphify')
# Every task name, for the exact check below. Keep in step with the Task-* functions.
$KnownTasks = @('build','vet','test','cov','scan','graphify')

function Show-Usage {
  @"
usage: dev.ps1 <task>...

  build vet test cov scan graphify
  all   = $($All -join ' ')            (what CI runs, as: all cov scan)
  full  = $($Full -join ' ')   (pre-tag sweep)

  test and cov run the race detector where gcc is on PATH (CI fails without one).
  build, vet, test and scan also run in $ExampleDir; cov covers the root module only.
"@ | Write-Host
}

if (-not $Tasks -or $Tasks[0] -cin @('-h','--help','help')) { Show-Usage; exit 0 }

$queue = @()
foreach ($t in $Tasks) {
  switch -CaseSensitive ($t) { 'all' { $queue += $All } 'full' { $queue += $Full } default { $queue += $t } }
}

# Every name is checked before anything runs, so a typo late in the list fails
# at once rather than after the tasks ahead of it. Exact and case-sensitive, as
# dev.sh: Get-Command takes wildcards (b*) and ignores case (BUILD), so it is not
# used for this.
foreach ($task in $queue) {
  if ($KnownTasks -cnotcontains $task) { Die "unknown task: $task" }
}
$CovQueued = $queue -contains 'cov'
# The floor is read now: Start-TaskLog truncates cov.log when the task starts.
$CovFloor = $null
if ($CovQueued) { $CovFloor = Get-CovFloor }

$failed = 0
foreach ($task in $queue) {
  Step $task
  Start-TaskLog $task
  $sw = [Diagnostics.Stopwatch]::StartNew()
  $code = 0
  try { $code = & "Task-$task" } catch { $code = 1 }
  if ($null -eq $code) { $code = 0 }
  $sw.Stop()
  Write-Finish -Task $task -Code $code -Seconds ([int]$sw.Elapsed.TotalSeconds)
  if ($code -ne 0) { $failed = 1; Warn "$task failed; stopping"; break }
  Ok $task
}
exit $failed
