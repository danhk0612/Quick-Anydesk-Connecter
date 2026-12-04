package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func loadOrCreateConfig(path string) (string, string, bool, aiSettings, error) {
	p, lang, imageEnabled, model, err := readConfig(path)
	if err == nil {
		if lang != "en" {
			lang = "ko"
		}
		return p, lang, imageEnabled, model, nil
	}

	if !os.IsNotExist(err) {
		return "", "ko", false, defaultAISettings(), err
	}

	language = "ko"
	for {
		p, err = askPassword()
		if err != nil {
			return "", "ko", false, defaultAISettings(), err
		}
		p = normalizeAnyDeskPasswordInput(p)
		if err := validateAnyDeskPasswordInput(p); err != nil {
			showError(err.Error())
			continue
		}
		break
	}

	if err := saveConfig(path, p, "ko", false, defaultAISettings()); err != nil {
		return "", "ko", false, defaultAISettings(), err
	}
	return p, "ko", false, defaultAISettings(), nil
}

func readConfig(path string) (string, string, bool, aiSettings, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", "ko", false, defaultAISettings(), err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	section := ""
	p := ""
	lang := "ko"
	imageEnabled := false
	model := defaultAISettings()

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.ToLower(strings.TrimSpace(trimmed[1 : len(trimmed)-1]))
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		value := line[eq+1:]

		switch section {
		case "anydesk":
			if key == "password" {
				p = normalizeAnyDeskPasswordInput(value)
			}
		case "general":
			switch key {
			case "language":
				if strings.EqualFold(strings.TrimSpace(value), "en") {
					lang = "en"
				}
			case "image_analysis":
				imageEnabled = strings.EqualFold(strings.TrimSpace(value), "true") || strings.TrimSpace(value) == "1"
			}
		case "ai":
			if key == "provider" && strings.EqualFold(strings.TrimSpace(value), "openai") {
				model.Provider = openAI
			}
		case "openai":
			if key == "model" {
				model.OpenAIModel = strings.TrimSpace(value)
			}
		case "openrouter":
			if key == "model" && strings.TrimSpace(value) != "" {
				model.RouterModel = strings.TrimSpace(value)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", "ko", false, defaultAISettings(), fmt.Errorf(currentMessages().errConfigRead, err)
	}
	if p == "" {
		return "", "ko", false, defaultAISettings(), fmt.Errorf("%s", currentMessages().errPasswordMissing)
	}
	if err := validateAnyDeskPasswordInput(p); err != nil {
		return "", "ko", false, defaultAISettings(), err
	}
	return p, lang, imageEnabled, model, nil
}

func saveConfig(path, p, lang string, imageEnabled bool, model aiSettings) error {
	p = normalizeAnyDeskPasswordInput(p)
	if err := validateAnyDeskPasswordInput(p); err != nil {
		return err
	}
	if lang != "en" {
		lang = "ko"
	}

	imageValue := "false"
	if imageEnabled {
		imageValue = "true"
	}

	content := "[anydesk]\r\npassword=" + p + "\r\n\r\n[general]\r\nlanguage=" + lang + "\r\nimage_analysis=" + imageValue + "\r\n\r\n[openrouter]\r\nmodel=" + model.RouterModel + "\r\n\r\n[ai]\r\nprovider=" + strings.ToLower(model.Provider) + "\r\n\r\n[openai]\r\nmodel=" + model.OpenAIModel + "\r\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		return fmt.Errorf(currentMessages().errConfigSave, err)
	}
	return nil
}

func persistConfig() error {
	cleanPassword := normalizeAnyDeskPasswordInput(password)
	if err := validateAnyDeskPasswordInput(cleanPassword); err != nil {
		return err
	}
	if err := saveConfig(configPath, cleanPassword, language, imageAnalysisEnabled, aiConfig); err != nil {
		return err
	}
	password = cleanPassword
	return nil
}

func setLanguage(lang string) {
	if lang != "en" {
		lang = "ko"
	}
	if language == lang {
		return
	}
	old := language
	language = lang
	if err := persistConfig(); err != nil {
		language = old
		showError(err.Error())
		return
	}
	refreshTrayAppearance()
}

func setImageAnalysisEnabled(enabled bool) error {
	old := imageAnalysisEnabled
	imageAnalysisEnabled = enabled
	if err := persistConfig(); err != nil {
		imageAnalysisEnabled = old
		return err
	}
	refreshTrayAppearance()
	return nil
}
