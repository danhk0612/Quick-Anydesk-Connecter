package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	openRouterKeyURL       = "https://openrouter.ai/api/v1/key"
	defaultOpenRouterModel = "google/gemma-4-26b-a4b-it:free"
)

type aiHTTPError struct {
	kind   error
	status int
	detail string
	model  string
}

func (e *aiHTTPError) Error() string {
	if e.detail != "" {
		return fmt.Sprintf("%s: %s", e.kind.Error(), e.detail)
	}
	return e.kind.Error()
}

func (e *aiHTTPError) Unwrap() error { return e.kind }

func parseAIErrorDetail(raw []byte) string {
	var payload struct {
		Error struct {
			Message  string `json:"message"`
			Metadata struct {
				Raw string `json:"raw"`
			} `json:"metadata"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &payload) == nil {
		parts := make([]string, 0, 2)
		if v := strings.TrimSpace(payload.Error.Message); v != "" {
			parts = append(parts, v)
		}
		if v := strings.TrimSpace(payload.Error.Metadata.Raw); v != "" && v != payload.Error.Message {
			parts = append(parts, v)
		}
		if len(parts) > 0 {
			return strings.Join(parts, " / ")
		}
	}
	detail := strings.TrimSpace(string(raw))
	if len(detail) > 500 {
		detail = detail[:500] + "..."
	}
	return detail
}

func categorizedAIError(kind error, status int, raw []byte, model string) error {
	return &aiHTTPError{
		kind: kind, status: status, detail: parseAIErrorDetail(raw), model: model,
	}
}

func isUpstreamProviderRateLimit(raw []byte) bool {
	detail := strings.ToLower(parseAIErrorDetail(raw))
	markers := []string{
		"temporarily rate-limited upstream",
		"rate-limited upstream",
		"upstream rate limit",
		"upstream provider",
	}
	for _, marker := range markers {
		if strings.Contains(detail, marker) {
			return true
		}
	}
	return false
}

func validateOpenRouterKey(key string) error {
	key = normalizeAPIKeyInput(key)
	if key == "" {
		return fmt.Errorf("%s", currentMessages().errAIKeyEmpty)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, openRouterKeyURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("User-Agent", "Quick-Anydesk-Connect/1.1")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return errAITimeout
		}
		return fmt.Errorf("%w: %v", errAINetwork, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusBadRequest:
		return errAIBadRequest
	case http.StatusNotFound:
		return errAIModelUnavailable
	case http.StatusUnauthorized:
		return errAIUnauthorized
	case http.StatusForbidden:
		return errAIForbidden
	case http.StatusTooManyRequests:
		return errAIRateLimit
	default:
		if resp.StatusCode >= 500 {
			return errAIServer
		}
		return fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}

func configureAI(provider string) bool {
	existingKey, err := loadAPIKey(provider)
	if err != nil {
		showError(err.Error())
		return false
	}
	key, model, err := askAISettings(provider, existingKey, aiConfig.model(provider))
	if err != nil {
		return false
	}
	key = strings.TrimSpace(key)
	if provider == openRouter {
		if err := validateOpenRouterKey(key); err != nil {
			showImageAnalysisError(err)
			return false
		}
	}
	if err := saveAPIKey(provider, key); err != nil {
		showError(err.Error())
		return false
	}
	previous := aiConfig
	aiConfig.Provider = provider
	if provider == openAI {
		aiConfig.OpenAIModel = model
	} else {
		aiConfig.RouterModel = model
	}
	if err := persistConfig(); err != nil {
		aiConfig = previous
		_ = replaceAPIKey(provider, existingKey)
		showError(err.Error())
		return false
	}
	messageBox(mainWindow, currentMessages().aiSettingsSaved, "Quick Anydesk Connect", MB_OK|MB_TOPMOST|MB_SETFOREGROUND)
	return true
}

func ensureAIReady() bool {
	provider := aiConfig.Provider
	key, err := loadAPIKey(provider)
	if err != nil {
		showError(err.Error())
		return false
	}
	if key != "" {
		if provider == openAI && supportsOpenAIImageAnalysis(aiConfig.OpenAIModel) {
			return true
		}
		if provider == openRouter && validateOpenRouterKey(key) == nil {
			return true
		}
	}
	if key == "" {
		provider = chooseInitialProvider()
		if provider == "" {
			return false
		}
	}
	return configureAI(provider)
}

type aiChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Code    interface{} `json:"code"`
		Message string      `json:"message"`
	} `json:"error,omitempty"`
}

var digitSequencePattern = regexp.MustCompile(`\d+`)

func analyzeImageForAnyDesk(pngData []byte, provider, model, key string) (string, error) {
	key = normalizeAPIKeyInput(key)
	if key == "" {
		return "", fmt.Errorf("%s", currentMessages().errAIKeyEmpty)
	}
	if provider == openAI && !supportsOpenAIImageAnalysis(model) {
		return "", errUnverifiedOpenAIModel
	}
	prompt := "Inspect this screenshot for an AnyDesk address. An AnyDesk address must be exactly 9 or 10 digits. Return only the single numeric address. If none exists, return NONE. If multiple possible 9 or 10 digit addresses exist, return MULTIPLE. Do not return any other text."
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData)
	payload := map[string]interface{}{
		"model": model,

		"messages": []interface{}{map[string]interface{}{"role": "user", "content": []interface{}{
			map[string]interface{}{"type": "text", "text": prompt},
			map[string]interface{}{"type": "image_url", "image_url": map[string]interface{}{"url": dataURL}},
		}}},
	}
	endpoint := "https://openrouter.ai/api/v1/chat/completions"
	if provider == openAI {
		endpoint = "https://api.openai.com/v1/chat/completions"
	} else {
		payload["temperature"] = 0
		payload["max_tokens"] = 32
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Quick-Anydesk-Connect/1.1")
	if provider == openRouter {
		req.Header.Set("X-OpenRouter-Title", "Quick Anydesk Connect")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", errAITimeout
		}
		return "", fmt.Errorf("%w: %v", errAINetwork, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusPaymentRequired:
		return "", categorizedAIError(errAIPayment, resp.StatusCode, raw, model)
	case http.StatusBadRequest:
		return "", categorizedAIError(errAIBadRequest, resp.StatusCode, raw, model)
	case http.StatusNotFound:
		return "", categorizedAIError(errAIModelUnavailable, resp.StatusCode, raw, model)
	case http.StatusUnauthorized:
		return "", categorizedAIError(errAIUnauthorized, resp.StatusCode, raw, model)
	case http.StatusForbidden:
		return "", categorizedAIError(errAIForbidden, resp.StatusCode, raw, model)
	case http.StatusTooManyRequests:
		if provider == openRouter && isUpstreamProviderRateLimit(raw) {
			return "", categorizedAIError(errAIUpstreamRateLimit, resp.StatusCode, raw, model)
		}
		return "", categorizedAIError(errAIRateLimit, resp.StatusCode, raw, model)
	default:
		if resp.StatusCode >= 500 {
			return "", categorizedAIError(errAIServer, resp.StatusCode, raw, model)
		}
		return "", fmt.Errorf("%s HTTP %d: %s", provider, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed aiChatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", errAIInvalidResponse
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("%s: %s", provider, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", errAIInvalidResponse
	}
	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	upper := strings.ToUpper(content)
	if upper == "NONE" {
		return "", errAnyDeskNotFound
	}
	if upper == "MULTIPLE" {
		return "", errMultipleAnyDeskIDs
	}
	seqs := digitSequencePattern.FindAllString(content, -1)
	uniq := map[string]bool{}
	for _, seq := range seqs {
		if isAnyDeskID(seq) {
			uniq[seq] = true
		}
	}
	if len(uniq) == 0 {
		return "", errAIInvalidResponse
	}
	if len(uniq) > 1 {
		return "", errMultipleAnyDeskIDs
	}
	for id := range uniq {
		return id, nil
	}
	return "", errAIInvalidResponse
}

func showImageAnalysisError(err error) {
	m := currentMessages()
	text := err.Error()
	switch {
	case errors.Is(err, errUnverifiedOpenAIModel):
		text = aiLabel("저장된 OpenAI 모델은 이미지 분석 호환 목록에 없습니다. AI 설정 → OpenAI에서 모델을 다시 선택하세요.", "The saved OpenAI model is outside the verified image-analysis list. Select a model in AI Settings → OpenAI.")
	case errors.Is(err, errAnyDeskNotFound):
		text = m.anyDeskNotFoundInImage
	case errors.Is(err, errMultipleAnyDeskIDs):
		text = m.multipleAnyDeskIDs
	case errors.Is(err, errAIPayment):
		text = m.errAIPayment
	case errors.Is(err, errAIUnauthorized):
		text = m.errAIUnauthorized
	case errors.Is(err, errAIForbidden):
		text = m.errAIForbidden
	case errors.Is(err, errAIUpstreamRateLimit):
		text = m.errAIUpstreamRateLimit
	case errors.Is(err, errAIRateLimit):
		text = m.errAIRateLimit
	case errors.Is(err, errAIServer):
		text = m.errAIServer
	case errors.Is(err, errAITimeout):
		text = m.errImageAnalysisTimeout
	case errors.Is(err, errAIInvalidResponse):
		text = m.errAIInvalidResponse
	case errors.Is(err, errAIBadRequest):
		text = m.errAIBadRequest
	case errors.Is(err, errAIModelUnavailable):
		text = m.errAIModelUnavailable
	default:
		if strings.Contains(err.Error(), errAINetwork.Error()) {
			text = m.errAINetwork
		}
	}
	var httpErr *aiHTTPError
	if errors.As(err, &httpErr) {
		if detail := strings.TrimSpace(httpErr.detail); detail != "" {
			text += "\n\n" + m.aiResponseDetail + "\n" + detail
		}
		if model := strings.TrimSpace(httpErr.model); model != "" {
			text += "\n\n" + m.aiModelDetail + "\n" + model
		}
	}
	showError(text)
}
