# One-line runner for clouds-test (Windows PowerShell 5.1+ / PowerShell 7+).
#   irm 'https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.ps1' | iex
# Forward arguments to clouds-test:
#   & ([scriptblock]::Create((irm 'https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.ps1'))) <args>
#
# Resolves the latest official Release tag once, downloads the executable for the
# native architecture plus SHA256SUMS from that tag, verifies SHA-256, runs it,
# then removes the temp dir. Nothing is installed; no elevation; the session is
# never exited. Script failures throw; the program's own exit code is left in
# $LASTEXITCODE.
#
# The whole script is a single statement run in its own scope, so a truncated
# download fails to parse and runs nothing.

& {
    Set-StrictMode -Version 2.0
    $ErrorActionPreference = 'Stop'
    $PSNativeCommandUseErrorActionPreference = $false

    function Get-ReleaseResource {
        param([uri]$Uri, [int]$Timeout, [long]$MaxBytes, [string]$Destination)

        $handler = [Net.Http.HttpClientHandler]::new()
        $handler.AllowAutoRedirect = $false
        $handler.UseCookies = $false
        $client = [Net.Http.HttpClient]::new($handler)
        $client.Timeout = [TimeSpan]::FromSeconds($Timeout)
        $client.MaxResponseContentBufferSize = $MaxBytes
        $method = if ($Destination) { [Net.Http.HttpMethod]::Get } else { [Net.Http.HttpMethod]::Head }
        try {
            for ($hop = 0; $hop -le 5; $hop++) {
                if ($Uri.Scheme -ne 'https' -or $Uri.UserInfo) {
                    throw 'clouds-test: refusing a non-HTTPS or credential-bearing release URL.'
                }
                $request = [Net.Http.HttpRequestMessage]::new($method, $Uri)
                try {
                    $response = $client.SendAsync($request).GetAwaiter().GetResult()
                    try {
                        if ([int]$response.StatusCode -in 301, 302, 303, 307, 308) {
                            if (-not $response.Headers.Location) { throw 'clouds-test: release redirect has no destination.' }
                            $Uri = [uri]::new($Uri, $response.Headers.Location)
                            continue
                        }
                        if (-not $response.IsSuccessStatusCode) {
                            throw "clouds-test: HTTP $([int]$response.StatusCode) while fetching $($Uri.AbsolutePath)."
                        }
                        if ($Destination) {
                            [IO.File]::WriteAllBytes($Destination, $response.Content.ReadAsByteArrayAsync().GetAwaiter().GetResult())
                            return
                        }
                        return $Uri.AbsoluteUri
                    }
                    finally { $response.Dispose() }
                }
                finally { $request.Dispose() }
            }
            throw 'clouds-test: too many release redirects.'
        }
        finally { $client.Dispose() }
    }

    $repo = 'cyber-tao/clouds_test'
    $base = "https://github.com/$repo/releases"
    $tmp = $null
    $tmpRoot = $null
    $oldProtocol = [Net.ServicePointManager]::SecurityProtocol

    try {
        if ($PSVersionTable.PSVersion -lt [version]'5.1') { throw 'clouds-test: PowerShell 5.1 or later is required.' }
        if ((Get-Variable -Name IsWindows -ErrorAction SilentlyContinue) -and -not $IsWindows) {
            throw 'clouds-test: this script is for Windows; use run-clouds-test.sh on Linux/macOS.'
        }

        # Windows PowerShell 5.1 may default to old TLS; restored in finally.
        [Net.ServicePointManager]::SecurityProtocol = $oldProtocol -bor [Net.SecurityProtocolType]::Tls12

        # Native OS architecture (not the architecture of this process: WOW64 / x64 emulation).
        $osArch = $null
        try { $osArch = [string][Runtime.InteropServices.RuntimeInformation]::OSArchitecture } catch { }
        if (-not $osArch) {
            $osArch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        }
        switch -Regex ($osArch) {
            '^(X64|AMD64)$' { $arch = 'amd64'; break }
            '^ARM64$'       { $arch = 'arm64'; break }
            default         { throw "clouds-test: unsupported architecture: $osArch" }
        }
        $asset = "clouds-test-windows-$arch.exe"

        Add-Type -AssemblyName System.Net.Http
        $finalUrl = Get-ReleaseResource -Uri "$base/latest" -Timeout 30 -MaxBytes 1MB
        $prefix = "$base/tag/"
        if (-not $finalUrl.StartsWith($prefix, [StringComparison]::Ordinal)) {
            throw "clouds-test: no published release found for $repo."
        }
        $tag = $finalUrl.Substring($prefix.Length)
        if ($tag -cnotmatch '^[A-Za-z0-9][A-Za-z0-9._+-]{0,63}$') { throw 'clouds-test: unexpected release tag.' }
        [Console]::Error.WriteLine("clouds-test: release $tag (windows/$arch)")

        $tmpRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
        $tmpPath = Join-Path $tmpRoot ('clouds-test-' + [guid]::NewGuid().ToString('N'))
        $tmp = (New-Item -ItemType Directory -Path $tmpPath).FullName

        $exe = Join-Path $tmp $asset
        $sums = Join-Path $tmp 'SHA256SUMS'
        Get-ReleaseResource -Uri "$base/download/$tag/SHA256SUMS" -Destination $sums -Timeout 30 -MaxBytes 1MB
        Get-ReleaseResource -Uri "$base/download/$tag/$asset" -Destination $exe -Timeout 120 -MaxBytes 32MB

        # Exactly one entry for the asset name (GNU sha256sum format: "<hash>  <name>" or "<hash> *<name>").
        $matched = @()
        foreach ($line in [IO.File]::ReadAllLines($sums)) {
            if ($line -match '^([0-9a-fA-F]{64}) [ *](.+?)\r?$' -and $Matches[2] -ceq $asset) {
                $matched += $Matches[1].ToLowerInvariant()
            }
        }
        if ($matched.Count -ne 1) {
            throw "clouds-test: SHA256SUMS must contain exactly one entry for $asset (found $($matched.Count))."
        }
        $sha = [Security.Cryptography.SHA256]::Create()
        $fs = [IO.File]::OpenRead($exe)
        try { $actual = ([BitConverter]::ToString($sha.ComputeHash($fs)) -replace '-', '').ToLowerInvariant() }
        finally { $fs.Dispose(); $sha.Dispose() }
        if ($actual -ne $matched[0]) { throw "clouds-test: SHA-256 mismatch for $asset; refusing to run." }

        & $exe @args
    }
    finally {
        [Net.ServicePointManager]::SecurityProtocol = $oldProtocol
        if ($tmp -and (Test-Path -LiteralPath $tmp) -and $tmp.StartsWith($tmpRoot, [StringComparison]::OrdinalIgnoreCase)) {
            Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
} @args
