package main

const (
	openAI     = "OpenAI"
	openRouter = "OpenRouter"
)

type aiSettings struct {
	Provider    string
	RouterModel string
	OpenAIModel string
}

func defaultAISettings() aiSettings {
	return aiSettings{Provider: openRouter, RouterModel: defaultOpenRouterModel}
}

func (s aiSettings) model(provider string) string {
	if provider == openAI {
		return s.OpenAIModel
	}
	return s.RouterModel
}
