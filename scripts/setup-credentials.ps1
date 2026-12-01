param(
    [string]$StorePath = (Join-Path $env:LOCALAPPDATA 'LocalLLMRouter/credentials.json'),
    [string]$GeminiOAuthFile,
    [string]$KeyName
)

$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'Windows DPAPI is required. On other platforms, supply the provider environment variables.'
}

$names = @(
    'GEMINI_API_KEY', 'OPENAI_API_KEY', 'ANTHROPIC_API_KEY',
    'GROQ_API_KEY', 'OPENROUTER_API_KEY', 'MISTRAL_API_KEY',
    'NVIDIA_API_KEY', 'SAMBANOVA_API_KEY', 'CLOUDFLARE_API_TOKEN',
    'COHERE_API_KEY'
)
if ($KeyName) {
    $names = @($KeyName.Trim())
}
$directory = Split-Path -Parent ([IO.Path]::GetFullPath($StorePath))
$StorePath = [IO.Path]::GetFullPath($StorePath)
$stage = 'checking Windows encryption'
$lock = $null
try {
    if ($GeminiOAuthFile) {
        $stage = 'validating the Gemini OAuth credential'
        $oauthJson = [IO.File]::ReadAllText([IO.Path]::GetFullPath($GeminiOAuthFile))
        $oauth = ConvertFrom-Json -InputObject $oauthJson
        if ($oauth.type -ne 'authorized_user' -or -not $oauth.client_id -or -not $oauth.client_secret -or -not $oauth.refresh_token) {
            throw 'Invalid Google user credential.'
        }
        $names = @('GEMINI_READONLY_OAUTH')
    }
    $stage = 'checking Windows encryption'
    $module = Join-Path $PSHOME 'Modules/Microsoft.PowerShell.Security/Microsoft.PowerShell.Security.psd1'
    Import-Module -Name $module -ErrorAction Stop
    $probe = [System.Security.SecureString]::new()
    try {
        $probe.AppendChar('x')
        $protected = Microsoft.PowerShell.Security\ConvertFrom-SecureString -SecureString $probe
        $restored = Microsoft.PowerShell.Security\ConvertTo-SecureString -String $protected
        try {
            if ($restored.Length -ne 1) { throw 'Encryption preflight failed.' }
        } finally { $restored.Dispose() }
    } finally { $probe.Dispose() }

    $stage = 'opening the credential store'
    $null = New-Item -ItemType Directory -Path $directory -Force
    $lock = [IO.File]::Open("$StorePath.lock", 'OpenOrCreate', 'Write', 'None')
    $savedKeys = [ordered]@{}
    if ([IO.File]::Exists($StorePath)) {
        $existing = [IO.File]::ReadAllText($StorePath) | ConvertFrom-Json
        if ($existing -isnot [PSCustomObject]) { throw 'Invalid credential store.' }
        foreach ($item in $existing.PSObject.Properties) {
            if ($item.Value -isnot [string]) { throw 'Invalid credential store entry.' }
            $savedKeys[$item.Name] = $item.Value
        }
    }

    if (-not $GeminiOAuthFile) {
        Write-Host 'Key input is masked. Press Enter to keep a saved key or skip an unused provider.'
    }
    foreach ($name in $names) {
        $stage = "saving $name"
        if ($GeminiOAuthFile) {
            $secret = Microsoft.PowerShell.Security\ConvertTo-SecureString -String $oauthJson -AsPlainText -Force
        } else {
            $secret = Read-Host -Prompt $name -AsSecureString
        }
        try {
            if ($secret.Length -eq 0) { continue }
            $savedKeys[$name] = Microsoft.PowerShell.Security\ConvertFrom-SecureString -SecureString $secret
        } finally { $secret.Dispose() }

        $temporary = Join-Path $directory ([IO.Path]::GetRandomFileName())
        try {
            [IO.File]::WriteAllText($temporary, ($savedKeys | ConvertTo-Json))
            if ([IO.File]::Exists($StorePath)) {
                [IO.File]::Replace($temporary, $StorePath, [NullString]::Value)
            } else {
                [IO.File]::Move($temporary, $StorePath)
            }
        } finally {
            if ([IO.File]::Exists($temporary)) { [IO.File]::Delete($temporary) }
        }
    }

    Write-Host 'Credential setup complete. Restart the router to load changes.'
} catch {
    throw "Credential setup failed while $stage. Previously saved keys are still encrypted."
} finally {
    if ($lock) { $lock.Dispose() }
}
