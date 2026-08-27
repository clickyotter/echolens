package ai

import "os"

func ProviderFromEnv() []Config {
	return []Config{
		{Name: "deepseek", Protocol: ProtocolOpenAICompatible, BaseURL: env("ECHOLENS_DEEPSEEK_BASE_URL", "https://api.deepseek.com/v1"), APIKey: os.Getenv("DEEPSEEK_API_KEY"), Model: env("ECHOLENS_DEEPSEEK_MODEL", "deepseek-chat")},
		{Name: "openai", Protocol: ProtocolOpenAICompatible, BaseURL: env("ECHOLENS_OPENAI_BASE_URL", "https://api.openai.com/v1"), APIKey: os.Getenv("OPENAI_API_KEY"), Model: env("ECHOLENS_OPENAI_MODEL", "gpt-4o-mini")},
		{Name: "anthropic", Protocol: ProtocolAnthropic, BaseURL: env("ECHOLENS_ANTHROPIC_BASE_URL", "https://api.anthropic.com/v1"), APIKey: os.Getenv("ANTHROPIC_API_KEY"), Model: env("ECHOLENS_ANTHROPIC_MODEL", "claude-3-5-sonnet-latest")},
		{Name: "gemini", Protocol: ProtocolGemini, BaseURL: env("ECHOLENS_GEMINI_BASE_URL", "https://generativelanguage.googleapis.com/v1beta"), APIKey: os.Getenv("GOOGLE_API_KEY"), Model: env("ECHOLENS_GEMINI_MODEL", "gemini-2.0-flash")},
		{Name: "ollama", Protocol: ProtocolOllama, BaseURL: env("ECHOLENS_OLLAMA_BASE_URL", "http://127.0.0.1:11434/v1"), APIKey: os.Getenv("OLLAMA_API_KEY"), Model: env("ECHOLENS_OLLAMA_MODEL", "qwen2.5")},
	}
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
