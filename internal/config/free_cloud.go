package config

import (
	"fmt"
	"regexp"
)

const openRouterKeyEnv = "OPENROUTER_API_KEY"
const geminiKeyEnv = "GEMINI_API_KEY"
const geminiOAuthCredential = "GEMINI_READONLY_OAUTH"

var openRouterFreeModel = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._-]*:free$`)

type FreeCloudConfig struct {
	OpenRouterModel          string              `yaml:"openrouter_model"`
	OpenRouterClassifyModels []string            `yaml:"openrouter_classify_models"`
	VerifiedOnly             bool                `yaml:"verified_only"`
	Automatic                bool                `yaml:"automatic"`
	OpenRouterTaskModels     map[string][]string `yaml:"openrouter_task_models"`
	GeminiProject            string              `yaml:"gemini_project"`
}

var googleProjectID = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)

func (c FreeCloudConfig) validateGemini() error {
	if c.GeminiProject == "" {
		return nil
	}
	if !c.VerifiedOnly || !googleProjectID.MatchString(c.GeminiProject) {
		return fmt.Errorf("guarded Gemini requires verified_only and a valid gemini_project ID")
	}
	return nil
}

func (c FreeCloudConfig) HasTaskModel(task string) bool {
	return (task == "classify" && c.GeminiProject != "") || len(c.TaskModels(task)) > 0
}

func (c FreeCloudConfig) TaskModels(task string) []string {
	if models := c.OpenRouterTaskModels[task]; len(models) > 0 {
		return models
	}
	if task == "classify" {
		return c.ClassifyModels()
	}
	return nil
}

func (c FreeCloudConfig) ClassifyModels() []string {
	if len(c.OpenRouterClassifyModels) > 0 {
		return c.OpenRouterClassifyModels
	}
	if c.OpenRouterModel != "" {
		return []string{c.OpenRouterModel}
	}
	return nil
}

func IsOpenRouterFreeModel(model string) bool {
	return openRouterFreeModel.MatchString(model)
}

func (c *Config) ResolveOpenRouterKey() string {
	return c.resolveKey(openRouterKeyEnv)
}

func (c *Config) ResolveGeminiFreeKey() string {
	return c.resolveKey(geminiKeyEnv)
}

func (c *Config) GeminiReadOnlyOAuth() string {
	return c.desktopKeys[geminiOAuthCredential]
}
