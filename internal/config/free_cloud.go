package config

import "regexp"

const openRouterKeyEnv = "OPENROUTER_API_KEY"

var openRouterFreeModel = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._-]*:free$`)

type FreeCloudConfig struct {
	OpenRouterModel          string              `yaml:"openrouter_model"`
	OpenRouterClassifyModels []string            `yaml:"openrouter_classify_models"`
	VerifiedOnly             bool                `yaml:"verified_only"`
	Automatic                bool                `yaml:"automatic"`
	OpenRouterTaskModels     map[string][]string `yaml:"openrouter_task_models"`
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
