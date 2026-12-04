package main

import "errors"

var errUnverifiedOpenAIModel = errors.New("unverified OpenAI image-analysis model")

// Exact IDs and snapshots from https://developers.openai.com/api/docs/models/all
// reviewed 2026-12-04 for image input, text output, and Chat Completions.
// GET /v1/models provides account availability, but omits these capabilities.
var openAIVisionModels = map[string]bool{
	"chat-latest":                true,
	"chatgpt-4o-latest":          true,
	"gpt-4-turbo":                true,
	"gpt-4-turbo-2024-04-09":     true,
	"gpt-4.1":                    true,
	"gpt-4.1-2025-04-14":         true,
	"gpt-4.1-mini":               true,
	"gpt-4.1-mini-2025-04-14":    true,
	"gpt-4.1-nano":               true,
	"gpt-4.1-nano-2025-04-14":    true,
	"gpt-4.5-preview":            true,
	"gpt-4.5-preview-2025-02-27": true,
	"gpt-4o":                     true,
	"gpt-4o-2024-05-13":          true,
	"gpt-4o-2024-08-06":          true,
	"gpt-4o-2024-11-20":          true,
	"gpt-4o-mini":                true,
	"gpt-4o-mini-2024-07-18":     true,
	"gpt-5":                      true,
	"gpt-5-2025-08-07":           true,
	"gpt-5-chat-latest":          true,
	"gpt-5-mini":                 true,
	"gpt-5-mini-2025-08-07":      true,
	"gpt-5-nano":                 true,
	"gpt-5-nano-2025-08-07":      true,
	"gpt-5.1":                    true,
	"gpt-5.1-2025-11-13":         true,
	"gpt-5.1-chat-latest":        true,
	"gpt-5.2":                    true,
	"gpt-5.2-2025-12-11":         true,
	"gpt-5.2-chat-latest":        true,
	"gpt-5.3-chat-latest":        true,
	"gpt-5.4":                    true,
	"gpt-5.4-2026-03-05":         true,
	"gpt-5.4-mini":               true,
	"gpt-5.4-mini-2026-03-17":    true,
	"gpt-5.4-nano":               true,
	"gpt-5.4-nano-2026-03-17":    true,
	"gpt-5.5":                    true,
	"gpt-5.5-2026-04-23":         true,
	"gpt-5.6-luna":               true,
	"gpt-5.6-sol":                true,
	"gpt-5.6-terra":              true,
	"gpt-6-astra":                true,
	"gpt-6-cyber":                true,
	"gpt-6-luna":                 true,
	"gpt-6-sol":                  true,
	"gpt-6.1-sol":                true,
	"gpt-6.1-terra":              true,
	"gpt-6.2-astra":              true,
	"gpt-6.2-sol":                true,
	"o1":                         true,
	"o1-2024-12-17":              true,
	"o3":                         true,
	"o3-2025-04-16":              true,
	"o4-mini":                    true,
	"o4-mini-2025-04-16":         true,
}

func supportsOpenAIImageAnalysis(id string) bool {
	return openAIVisionModels[id]
}
