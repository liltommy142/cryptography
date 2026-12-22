$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$source = Join-Path $PSScriptRoot '..\project_02_source'
$scratch = Join-Path ([IO.Path]::GetTempPath()) ('Lab 02 ' + [Guid]::NewGuid().ToString('N'))
$binary = Join-Path $scratch 'lab02-notes.exe'
$server = $null

function Invoke-Notes {
    param([string]$Profile, [string[]]$Command, [string]$Password)

    # Windows PowerShell can report native stderr as an ErrorRecord. Check
    # the process exit code directly, including when login prints its notice.
    $ErrorActionPreference = 'Continue'
    $profileFile = Join-Path $scratch $Profile
    if ($PSBoundParameters.ContainsKey('Password')) {
        $answer = $Password | & $binary -server $origin -profile $profileFile @Command 2>&1
    } else {
        $answer = & $binary -server $origin -profile $profileFile @Command 2>&1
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
    $server = Start-Process -FilePath $binary -WorkingDirectory $scratch -PassThru -NoNewWindow `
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

    Invoke-Notes -Profile 'Alice profile.json' -Command @('register', 'alice') -Password 'alice-smoke-password'
    Invoke-Notes -Profile 'Bob profile.json' -Command @('register', 'bob') -Password 'bob-smoke-password'
    Invoke-Notes -Profile 'Alice profile.json' -Command @('login', 'alice') -Password 'alice-smoke-password'
    Invoke-Notes -Profile 'Bob profile.json' -Command @('login', 'bob') -Password 'bob-smoke-password'

    $inputFile = Join-Path $scratch 'input file.bin'
    $ownerFile = Join-Path $scratch 'owner file.bin'
    $receivedFile = Join-Path $scratch 'received file.bin'
    $revokedFile = Join-Path $scratch 'revoked file.bin'
    [IO.File]::WriteAllBytes($inputFile, [byte[]]@(76, 97, 98, 32, 50, 0, 255, 13, 10))
    $noteId = Invoke-Notes -Profile 'Alice profile.json' -Command @('upload', $inputFile)
    $listing = Invoke-Notes -Profile 'Alice profile.json' -Command @('list')
    if ($listing -notmatch ('^note\s+' + [regex]::Escape($noteId) + '\s')) {
        throw 'The new note is missing from the listing.'
    }
    Invoke-Notes -Profile 'Alice profile.json' -Command @('download', $noteId, $ownerFile)
    $bobKey = Invoke-Notes -Profile 'Bob profile.json' -Command @('key')
    $aliceKey = Invoke-Notes -Profile 'Alice profile.json' -Command @('key')
    $link = Invoke-Notes -Profile 'Alice profile.json' -Command @('share', $noteId, 'bob', $bobKey, '2m')
    Invoke-Notes -Profile 'Bob profile.json' -Command @('receive', $link, 'alice', $aliceKey, $receivedFile)

    $expectedHash = (Get-FileHash -LiteralPath $inputFile).Hash
    foreach ($path in @($ownerFile, $receivedFile)) {
        if ((Get-FileHash -LiteralPath $path).Hash -ne $expectedHash) {
            throw 'The decrypted file differs from the input.'
        }
    }

    $shareId = ($link -split '/')[-1]
    Invoke-Notes -Profile 'Alice profile.json' -Command @('revoke', $shareId)
    $rejection = $null
    try {
        Invoke-Notes -Profile 'Bob profile.json' -Command @('receive', $link, 'alice', $aliceKey, $revokedFile)
    } catch {
        $rejection = $_.Exception.Message
    }
    if ($rejection -notmatch 'HTTP 404' -or (Test-Path -LiteralPath $revokedFile)) {
        throw 'A revoked share should return HTTP 404 and leave no output file.'
    }
    Invoke-Notes -Profile 'Alice profile.json' -Command @('delete', $noteId)
    Invoke-Notes -Profile 'Alice profile.json' -Command @('logout')
    Invoke-Notes -Profile 'Bob profile.json' -Command @('logout')
    Write-Output 'PASS: Windows CLI login, upload, download, sharing, revocation, deletion and logout.'
} finally {
    if ($server -and -not $server.HasExited) {
        Stop-Process -InputObject $server
        $server.WaitForExit()
    }
    if (Test-Path -LiteralPath $scratch) {
        Remove-Item -LiteralPath $scratch -Recurse -Force
    }
}
