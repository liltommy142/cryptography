$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$source = Join-Path $PSScriptRoot '..\project_02_source'
$scratch = Join-Path ([IO.Path]::GetTempPath()) ('Lab 02 ' + [Guid]::NewGuid().ToString('N'))
$binary = Join-Path $scratch 'lab02-notes.exe'
$server = $null
$previousLocalAppData = $env:LOCALAPPDATA
$inScratch = $false

function Invoke-Notes {
    param([string]$Profile, [string[]]$Command, [string]$Password)

    # Windows PowerShell can report native stderr as an ErrorRecord. Check
    # the process exit code directly, including when login prints its notice.
    $ErrorActionPreference = 'Continue'
    $options = @('-server', $origin)
    if ($Profile) {
        $options += @('-profile', (Join-Path $scratch $Profile))
    }
    if ($PSBoundParameters.ContainsKey('Password')) {
        $answer = $Password | & $binary @options @Command 2>&1
    } else {
        $answer = & $binary @options @Command 2>&1
    }
    if ($LASTEXITCODE -ne 0) {
        throw ($answer -join [Environment]::NewLine)
    }
    $answer | Where-Object { $_ -is [string] }
}

try {
    New-Item -ItemType Directory -Path $scratch | Out-Null
    Push-Location $source
    try {
        & go build -o $binary ./cmd/notes
        if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    } finally {
        Pop-Location
    }

    $stdout = Join-Path $scratch 'server.out'
    $stderr = Join-Path $scratch 'server.err'
    $server = Start-Process -FilePath $binary -WorkingDirectory $scratch -PassThru -WindowStyle Hidden `
        -ArgumentList @('serve', '-listen', '127.0.0.1:0', '-db', 'server.json') `
        -RedirectStandardOutput $stdout -RedirectStandardError $stderr

    $origin = $null
    for ($attempt = 0; $attempt -lt 50; $attempt++) {
        $line = Get-Content -LiteralPath $stdout -TotalCount 1 -ErrorAction SilentlyContinue
        if ($line -match '^Listening at (http://127\.0\.0\.1:[0-9]+)$') {
            $origin = $Matches[1]
            break
        }
        if ($server.HasExited) { break }
        Start-Sleep -Milliseconds 100
    }
    if (-not $origin) { throw ('Server failed to start. ' + (Get-Content -LiteralPath $stderr -Raw)) }

    Push-Location $scratch
    $inScratch = $true
    $env:LOCALAPPDATA = Join-Path $scratch 'Local AppData'

    Invoke-Notes -Command @('register', 'alice') -Password 'alice-smoke-password'
    Invoke-Notes -Profile 'Bob profile.json' -Command @('register', 'bob') -Password 'bob-smoke-password'
    Invoke-Notes -Command @('login', 'alice') -Password 'alice-smoke-password'
    Invoke-Notes -Profile 'Bob profile.json' -Command @('login', 'bob') -Password 'bob-smoke-password'
    $defaultProfile = Join-Path $env:LOCALAPPDATA 'Lab02\client.json'
    if (-not (Test-Path -LiteralPath $defaultProfile) -or (Test-Path -LiteralPath './client.json')) {
        throw 'The default profile should be saved under LOCALAPPDATA.'
    }

    # Valid on Windows, but longer than 255 bytes when encoded as UTF-8.
    $inputName = ([string][char]0x1ea1 * 86) + ' file.bin'
    $inputFile = Join-Path $scratch $inputName
    $ownerFile = Join-Path $scratch 'owner file.bin'
    $receivedFile = Join-Path $scratch 'received file.bin'
    $revokedFile = Join-Path $scratch 'revoked file.bin'
    [IO.File]::WriteAllBytes($inputFile, [byte[]]@(76, 97, 98, 32, 50, 0, 255, 13, 10))
    $noteId = Invoke-Notes -Command @('upload', $inputFile)
    $listing = Invoke-Notes -Command @('list')
    if ($listing -notmatch ('^note\s+' + [regex]::Escape($noteId) + '\s')) {
        throw 'The new note is missing from the listing.'
    }
    Invoke-Notes -Command @('download', $noteId, $ownerFile)
    $bobKey = Invoke-Notes -Profile 'Bob profile.json' -Command @('key')
    $aliceKey = Invoke-Notes -Command @('key')
    $link = Invoke-Notes -Command @('share', $noteId, 'bob', $bobKey, '2m')
    Invoke-Notes -Profile 'Bob profile.json' -Command @('receive', $link, 'alice', $aliceKey, $receivedFile)

    $expectedHash = (Get-FileHash -LiteralPath $inputFile).Hash
    foreach ($path in @($ownerFile, $receivedFile)) {
        if ((Get-FileHash -LiteralPath $path).Hash -ne $expectedHash) {
            throw 'The decrypted file differs from the input.'
        }
    }

    $shareId = ($link -split '/')[-1]
    Invoke-Notes -Command @('revoke', $shareId)
    $rejection = $null
    try {
        Invoke-Notes -Profile 'Bob profile.json' -Command @('receive', $link, 'alice', $aliceKey, $revokedFile)
    } catch {
        $rejection = $_.Exception.Message
    }
    if ($rejection -notmatch 'HTTP 404' -or (Test-Path -LiteralPath $revokedFile)) {
        throw 'A revoked share should return HTTP 404 and leave no output file.'
    }
    Invoke-Notes -Command @('delete', $noteId)
    Invoke-Notes -Command @('logout')
    Invoke-Notes -Profile 'Bob profile.json' -Command @('logout')

    Copy-Item -LiteralPath $defaultProfile -Destination (Join-Path $scratch 'client.json')
    $env:LOCALAPPDATA = Join-Path $scratch 'Other AppData'
    $legacyError = $null
    try {
        Invoke-Notes -Command @('key')
    } catch {
        $legacyError = $_.Exception.Message
    }
    if ($legacyError -notmatch 'use -profile client\.json') {
        throw 'A missing default profile should point the user to the old profile.'
    }
    $legacyKey = Invoke-Notes -Profile 'client.json' -Command @('key')
    if ($legacyKey -ne $aliceKey) { throw 'Opening the old profile should keep its key.' }

    Write-Output 'PASS: Windows CLI, Unicode filename, default profile, sharing and revocation.'
} finally {
    $env:LOCALAPPDATA = $previousLocalAppData
    if ($inScratch) { Pop-Location }
    if ($server -and -not $server.HasExited) {
        Stop-Process -InputObject $server
        $server.WaitForExit()
    }
    if (Test-Path -LiteralPath $scratch) {
        $resolvedScratch = (Resolve-Path -LiteralPath $scratch).ProviderPath
        $tempRoot = (Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).ProviderPath.TrimEnd('\')
        if ((Split-Path -Parent $resolvedScratch) -ne $tempRoot -or
            (Split-Path -Leaf $resolvedScratch) -notmatch '^Lab 02 [0-9a-f]{32}$') {
            throw 'Unexpected path for smoke-test cleanup.'
        }
        Remove-Item -LiteralPath $resolvedScratch -Recurse -Force
    }
}
