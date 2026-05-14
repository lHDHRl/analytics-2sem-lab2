package config

import "os"

type Config struct {
	Port                string
	GitLabURL           string
	GitLabToken         string
	GitLabWebhookSecret string
	LLMApiURL           string
	LLMApiKey           string
	LLMModel            string
	ExtraCAFile         string // path to custom CA cert file
}

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8080"),
		GitLabURL:           getEnv("GITLAB_URL", "https://gitlab.com"),
		GitLabToken:         getEnv("GITLAB_TOKEN", ""),
		GitLabWebhookSecret: getEnv("GITLAB_WEBHOOK_SECRET", ""),
		LLMApiURL:           getEnv("LLM_API_URL", "https://api.openai.com/v1/chat/completions"),
		LLMApiKey:           getEnv("LLM_API_KEY", ""),
		LLMModel:            getEnv("LLM_MODEL", "gpt-4o-mini"),
		ExtraCAFile:         getEnv("EXTRA_CA_FILE", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
