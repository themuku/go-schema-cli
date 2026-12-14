$ErrorActionPreference = 'Stop'

$repository = 'themuku/go-schema-cli'
$repoName = 'go-schema-cli'
$binary = 'go-schema.exe'
$installDir = Join-Path $env:LOCALAPPDATA "Programs\$repoName"
$tempDir = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())

try {
    $architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
    switch ($architecture) {
        'X64' { $arch = 'amd64' }
        'Arm64' { $arch = 'arm64' }
        default { throw "Unsupported architecture: $architecture" }
    }

    Write-Host 'Detecting latest go-schema-cli release...'
    $tag = $null
    try {
        $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repository/releases/latest"
        $tag = $release.tag_name
    }
    catch {
        Write-Warning 'GitHub Releases API unavailable; using the latest-release download endpoint.'
    }

    $archive = "go-schema-cli_windows_${arch}.zip"
    if ($tag) {
        $url = "https://github.com/$repository/releases/download/$tag/$archive"
        Write-Host "Downloading $tag (windows/$arch)..."
    }
    else {
        $url = "https://github.com/$repository/releases/latest/download/$archive"
        Write-Host "Downloading latest release (windows/$arch)..."
    }
    New-Item -ItemType Directory -Path $tempDir | Out-Null
    $zipPath = Join-Path $tempDir $archive

    Invoke-WebRequest -Uri $url -OutFile $zipPath
    Expand-Archive -LiteralPath $zipPath -DestinationPath $tempDir

    $source = Join-Path $tempDir $binary
    if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
        throw "The release archive does not contain $binary."
    }

    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item -LiteralPath $source -Destination (Join-Path $installDir $binary) -Force

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $pathEntries = @($userPath -split ';' | Where-Object { $_ })
    if (-not ($pathEntries | Where-Object { $_.TrimEnd('\') -ieq $installDir.TrimEnd('\') })) {
        $newPath = (@($pathEntries) + $installDir) -join ';'
        [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
        $env:Path = "$env:Path;$installDir"
        Write-Host "Added $installDir to your User PATH."
    } else {
        Write-Host "$installDir is already in your User PATH."
    }

    Write-Host "Installed $binary to $installDir"
    Write-Host 'Open a new terminal to run go-schema.'
}
catch {
    Write-Error "Installation failed: $_"
    throw
}
finally {
    if (Test-Path -LiteralPath $tempDir) {
        Remove-Item -LiteralPath $tempDir -Recurse -Force
    }
}
