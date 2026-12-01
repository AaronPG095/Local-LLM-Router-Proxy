param(
    [Parameter(Mandatory = $true)][string]$Name,
    [Parameter(Mandatory = $true)][string]$BaseURL,
    [Parameter(Mandatory = $true)][string]$APIKeyEnv,
    [string[]]$Models,
    [switch]$Apply
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$SetupScript = Join-Path $PSScriptRoot "setup-credentials.ps1"
$ConfigPath = Join-Path $RepoRoot "router.config.yaml"

$trimmedURL = $BaseURL.Trim().TrimEnd("/")
if ($trimmedURL -notmatch "^https://") {
    throw "BaseURL must start with https:// (got $BaseURL)"
}

& $SetupScript -KeyName $APIKeyEnv

$storePath = Join-Path $env:LOCALAPPDATA "LocalLLMRouter\credentials.json"
$store = Get-Content -Raw $storePath | ConvertFrom-Json
$enc = $store.$APIKeyEnv
if (-not $enc) {
    throw "Key $APIKeyEnv was not saved in $storePath"
}
$ss = ConvertTo-SecureString $enc
$bstr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($ss)
try {
    $apiKey = [Runtime.InteropServices.Marshal]::PtrToStringAuto($bstr)
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr)
}

if (-not $Models -or $Models.Count -eq 0) {
    $resp = Invoke-RestMethod -Uri "$trimmedURL/models" -Headers @{ Authorization = "Bearer $apiKey" } -TimeoutSec 10
    $Models = @($resp.data | ForEach-Object { $_.id } | Where-Object {
        $_ -notmatch "(?i)embed|whisper|guard|safety|orpheus|tts|rerank|moderation|audio|image"
    } | Select-Object -First 3)
    if ($Models.Count -eq 0) {
        throw "No chat models discovered at $trimmedURL/models"
    }
}

$probeBody = @{
    model       = $Models[0]
    messages    = @(@{ role = "user"; content = "Reply with only OK." })
    temperature = 0
    max_tokens  = 8
} | ConvertTo-Json -Depth 4

try {
    $null = Invoke-RestMethod -Method Post -Uri "$trimmedURL/chat/completions" -Headers @{ Authorization = "Bearer $apiKey"; "Content-Type" = "application/json" } -Body $probeBody -TimeoutSec 12
    Write-Output "Probe OK: $Name ($($Models[0]))"
} catch {
    throw "Probe failed for $Name ($($Models[0])): $($_.Exception.Message)"
}

$modelsYaml = ($Models | ForEach-Object { "        - `"$_`"" }) -join "`n"
$snippet = @"
    - name: "$Name"
      base_url: "$trimmedURL"
      api_key_env: "$APIKeyEnv"
      no_billing_attested: true
      models:
$modelsYaml
"@

Write-Output "`nYAML snippet for router.config.yaml (free_cloud.attested_providers):`n$snippet"

if ($Apply -and (Test-Path $ConfigPath)) {
    Add-Content -Path $ConfigPath -Value "`n$snippet"
    Write-Output "Appended $Name to $ConfigPath"
}
