package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWindowsCredentialSetupAndRotation(t *testing.T) {
	powerShell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "setup-credentials.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "credentials.json")
	t.Setenv("LLM_ROUTER_TEST_SETUP", script)
	t.Setenv("LLM_ROUTER_TEST_STORE", path)
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("NVIDIA_API_KEY", "")

	run := func(rotate bool) {
		t.Helper()
		if rotate {
			t.Setenv("LLM_ROUTER_TEST_ROTATE", "1")
		} else {
			t.Setenv("LLM_ROUTER_TEST_ROTATE", "")
		}
		command := exec.Command(powerShell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-Command", `
$ErrorActionPreference = 'Stop'
function Read-Host {
    param([string]$Prompt, [switch]$AsSecureString)
    $secret = [System.Security.SecureString]::new()
    $value = switch ($Prompt) {
        'OPENAI_API_KEY' { if ($env:LLM_ROUTER_TEST_ROTATE) { 'replacement' } else { 'original' } }
        'ANTHROPIC_API_KEY' { if (-not $env:LLM_ROUTER_TEST_ROTATE) { 'preserved' } }
        'NVIDIA_API_KEY' { if (-not $env:LLM_ROUTER_TEST_ROTATE) { 'nvapi-test' } }
    }
    if ($value) { foreach ($char in $value.ToCharArray()) { $secret.AppendChar($char) } }
    $secret
}
& $env:LLM_ROUTER_TEST_SETUP -StorePath $env:LLM_ROUTER_TEST_STORE
`)
		if result, err := command.CombinedOutput(); err != nil {
			t.Fatalf("fixture credential setup failed: %v\n%s", err, result)
		}
	}
	assertKeys := func(openAI string) {
		t.Helper()
		cfg := Config{Providers: map[string]ProviderConfig{
			"openai":    {APIKeyEnv: "OPENAI_API_KEY"},
			"anthropic": {APIKeyEnv: "ANTHROPIC_API_KEY"},
			"nvidia":    {APIKeyEnv: "NVIDIA_API_KEY"},
		}}
		if err := cfg.LoadCredentials(path); err != nil {
			t.Fatal(err)
		}
		if cfg.ResolveAPIKey("openai") != openAI || cfg.ResolveAPIKey("anthropic") != "preserved" || cfg.ResolveProviderKey("NVIDIA_API_KEY") != "nvapi-test" {
			t.Fatalf("saved keys do not match: openai=%q anthropic=%q nvidia=%q", cfg.ResolveAPIKey("openai"), cfg.ResolveAPIKey("anthropic"), cfg.ResolveProviderKey("NVIDIA_API_KEY"))
		}
	}
	run(false)
	assertKeys("original")
	run(true)
	assertKeys("replacement")
}

func TestWindowsCredentialSetupCustomKeyName(t *testing.T) {
	powerShell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "setup-credentials.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "credentials.json")
	t.Setenv("LLM_ROUTER_TEST_SETUP", script)
	t.Setenv("LLM_ROUTER_TEST_STORE", path)
	t.Setenv("CUSTOM_FREE_API_KEY", "")

	command := exec.Command(powerShell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-Command", `
$ErrorActionPreference = 'Stop'
function Read-Host {
    param([string]$Prompt, [switch]$AsSecureString)
    $secret = [System.Security.SecureString]::new()
    if ($Prompt -eq 'CUSTOM_FREE_API_KEY') {
        foreach ($char in 'custom-secret'.ToCharArray()) { $secret.AppendChar($char) }
    }
    $secret
}
& $env:LLM_ROUTER_TEST_SETUP -StorePath $env:LLM_ROUTER_TEST_STORE -KeyName 'CUSTOM_FREE_API_KEY'
`)
	if result, err := command.CombinedOutput(); err != nil {
		t.Fatalf("custom KeyName setup failed: %v\n%s", err, result)
	}
	cfg := Config{Providers: map[string]ProviderConfig{
		"custom": {APIKeyEnv: "CUSTOM_FREE_API_KEY"},
	}}
	if err := cfg.LoadCredentials(path); err != nil {
		t.Fatal(err)
	}
	if cfg.ResolveProviderKey("CUSTOM_FREE_API_KEY") != "custom-secret" {
		t.Fatalf("expected custom-secret, got %q", cfg.ResolveProviderKey("CUSTOM_FREE_API_KEY"))
	}
}
