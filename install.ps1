# Samebox installer for Windows (PowerShell 5.1+).
# Downloads the latest release for the current architecture, verifies the
# checksum, and installs to %LOCALAPPDATA%\Programs\samebox (on PATH via user env).
$ErrorActionPreference = "Stop"
$Repo = "AbuSayeedSiyam/samebox"

$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  "AMD64" { "amd64" }
  "ARM64" { "arm64" }
  default { Write-Error "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"; exit 1 }
}

Write-Host ">> Fetching latest release tag..."
$Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Version = $Tag.TrimStart("v")

$Tmp = New-Item -ItemType Directory -Path ([System.IO.Path]::GetTempPath()) -Name ("samebox-" + [guid]::NewGuid())
try {
  $Name = "samebox-windows-$Arch"
  $Url = "https://github.com/$Repo/releases/download/$Tag/$Name.tar.gz"
  Write-Host ">> Downloading $Url"
  Invoke-WebRequest -Uri $Url -OutFile "$Tmp\samebox.tar.gz"
  Invoke-WebRequest -Uri "https://github.com/$Repo/releases/download/$Tag/checksums.txt" -OutFile "$Tmp\checksums.txt"

  Write-Host ">> Verifying checksum"
  $Expected = (Select-String -Path "$Tmp\checksums.txt" -Pattern "$Name.tar.gz").Line.Split(" ")[0]
  $Actual = (Get-FileHash -Algorithm SHA256 "$Tmp\samebox.tar.gz").Hash.ToLower()
  if ($Expected -ne $Actual) { Write-Error "Checksum mismatch: expected $Expected, got $Actual"; exit 1 }

  tar -xzf "$Tmp\samebox.tar.gz" -C $Tmp

  $BinDir = "$env:LOCALAPPDATA\Programs\samebox"
  New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
  Move-Item "$Tmp\samebox.exe" "$BinDir\samebox.exe" -Force

  $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
  if ($UserPath -notlike "*$BinDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$BinDir", "User")
    Write-Host ">> Added $BinDir to your user PATH (start a new terminal to pick it up)"
  }
  Write-Host ">> Installed samebox $Version to $BinDir\samebox.exe"
} finally {
  Remove-Item $Tmp -Recurse -Force -ErrorAction SilentlyContinue
}
