package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func mockAITransport(t *testing.T, handler func(*http.Request) string) {
	t.Helper()
	previous := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(handler(req)))}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = previous })
}

func TestOpenAIModelCatalog(t *testing.T) {
	mockAITransport(t, func(req *http.Request) string {
		if req.URL.String() != "https://api.openai.com/v1/models" || req.Method != "GET" || req.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatal("unexpected model request")
		}
		return `{"data":[{"id":"gpt-4.1-mini-2025-04-14"},{"id":"text-embedding-3-small"},{"id":"gpt-image-1"},{"id":"gpt-4.1-mini-unknown"},{"id":"gpt-4.1-mini"}]}`
	})
	ids, err := fetchOpenAIModels(context.Background(), "test-key")
	if err != nil || !reflect.DeepEqual(ids, []string{"gpt-4.1-mini", "gpt-4.1-mini-2025-04-14"}) {
		t.Fatalf("models %v, error %v", ids, err)
	}
}

func TestAnalyzeWithSelectedProvider(t *testing.T) {
	for _, tc := range []struct{ provider, endpoint, model string }{{openRouter, "https://openrouter.ai/api/v1/chat/completions", "custom/vision"}, {openAI, "https://api.openai.com/v1/chat/completions", "gpt-4.1-mini"}} {
		t.Run(tc.provider, func(t *testing.T) {
			mockAITransport(t, func(req *http.Request) string {
				if req.Method != "POST" || req.URL.String() != tc.endpoint || req.Header.Get("Authorization") != "Bearer "+tc.provider+"-key" {
					t.Fatal("incorrect provider request")
				}
				var body map[string]interface{}
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if body["model"] != tc.model {
					t.Fatal("incorrect model")
				}
				_, temp := body["temperature"]
				_, limit := body["max_tokens"]
				router := tc.provider == openRouter
				if temp != router || limit != router || (req.Header.Get("X-OpenRouter-Title") != "") != router {
					t.Fatal("incorrect provider options")
				}
				return `{"choices":[{"message":{"content":"123456789"}}]}`
			})
			id, err := analyzeImageForAnyDesk([]byte("image"), tc.provider, tc.model, tc.provider+"-key")
			if err != nil || id != "123456789" {
				t.Fatalf("result %q, error %v", id, err)
			}
		})
	}
}

func TestUnverifiedOpenAIModelNeverSendsImage(t *testing.T) {
	mockAITransport(t, func(*http.Request) string { t.Fatal("unexpected network request"); return "" })
	_, err := analyzeImageForAnyDesk([]byte("image"), openAI, "gpt-image-1", "test-key")
	if !errors.Is(err, errUnverifiedOpenAIModel) {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestAIConfigCompatibility(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.ini")
	if err := os.WriteFile(path, []byte("[anydesk]\npassword=example123\n[openrouter]\nmodel=legacy/vision\n"), 0600); err != nil {
		t.Fatal(err)
	}
	pass, lang, enabled, cfg, err := readConfig(path)
	if err != nil || cfg.Provider != openRouter || cfg.RouterModel != "legacy/vision" || cfg.OpenAIModel != "" {
		t.Fatalf("legacy settings %+v, %v", cfg, err)
	}
	cfg.Provider = openAI
	cfg.OpenAIModel = "selected"
	if err := saveConfig(path, pass, lang, enabled, cfg); err != nil {
		t.Fatal(err)
	}
	_, _, _, restored, err := readConfig(path)
	if err != nil || restored != cfg {
		t.Fatalf("restored settings %+v, %v", restored, err)
	}
}
