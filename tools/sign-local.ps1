param([string]$ExePath = ".\PixelPaw.exe", [switch]$TrustForCurrentUser)
$ErrorActionPreference = "Stop"
$exe = (Resolve-Path -LiteralPath $ExePath).Path
$subject = "CN=PixelPaw Local Development"
$cert = Get-ChildItem Cert:\CurrentUser\My | Where-Object { $_.Subject -eq $subject -and $_.HasPrivateKey -and $_.NotAfter -gt (Get-Date) } | Select-Object -First 1
if (-not $cert) { $cert = New-SelfSignedCertificate -Type CodeSigningCert -Subject $subject -CertStoreLocation "Cert:\CurrentUser\My" -KeyAlgorithm RSA -KeyLength 3072 -HashAlgorithm SHA256 }
$folder = Join-Path $env:LOCALAPPDATA "PixelPaw\Signing"
New-Item -ItemType Directory -Force -Path $folder | Out-Null
$cer = Join-Path $folder "PixelPaw-Local.cer"
Export-Certificate -Cert $cert -FilePath $cer -Force | Out-Null
if ($TrustForCurrentUser) {
  Import-Certificate -FilePath $cer -CertStoreLocation "Cert:\CurrentUser\Root" | Out-Null
  Import-Certificate -FilePath $cer -CertStoreLocation "Cert:\CurrentUser\TrustedPublisher" | Out-Null
}
$tool = Get-Command signtool.exe -ErrorAction SilentlyContinue | Select-Object -First 1
if ($tool) { $toolPath = $tool.Source } else {
  $root = Join-Path ${env:ProgramFiles(x86)} "Windows Kits\10\bin"
  $found = Get-ChildItem -Path $root -Filter signtool.exe -Recurse -ErrorAction SilentlyContinue | Where-Object { $_.FullName -match "\\x64\\signtool[.]exe$" } | Sort-Object FullName -Descending | Select-Object -First 1
  if (-not $found) { throw "Microsoft SignTool missing. Install Windows SDK Signing Tools." }
  $toolPath = $found.FullName
}
& $toolPath sign /fd SHA256 /sha $cert.Thumbprint /s My $exe
if ($LASTEXITCODE -ne 0) { throw "Signing failed" }
Get-AuthenticodeSignature -FilePath $exe | Format-List Status,StatusMessage,SignerCertificate
Write-Host "Self-signing complete. SmartScreen may still display a reputation warning."