package config

import "regexp"

const openRouterKeyEnv = "OPENROUTER_API_KEY"

var openRouterFreeModel = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._-]*:free$`)

type FreeCloudConfig struct {
	OpenRouterModel string `yaml:"openrouter_model"`
	VerifiedOnly    bool   `yaml:"verified_only"`
}

func IsOpenRouterFreeModel(model string) bool {
	return openRouterFreeModel.MatchString(model)
}

func (c *Config) ResolveOpenRouterKey() string {
	return c.resolveKey(openRouterKeyEnv)
}
