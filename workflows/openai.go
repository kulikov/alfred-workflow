package workflows

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

func AskOpenAI(model, effort, prompt string) (string, error) {
	apiKey, err := readKeychainPassword("alfred-workflow", "openai-api-key")
	if err != nil {
		return "", err
	}

	body, _ := json.Marshal(map[string]any{
		"model":     model,
		"input":     prompt,
		"reasoning": map[string]string{"effort": effort},
	})

	req, _ := http.NewRequest(http.MethodPost, "https://api.openai.com/v1/responses", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", errors.New(resp.Status + ": " + err.Error())
	}
	if result.Error != nil {
		return "", errors.New(result.Error.Message)
	}

	var output strings.Builder
	for _, item := range result.Output {
		if item.Type != "message" {
			continue
		}
		for _, content := range item.Content {
			output.WriteString(content.Text)
		}
	}

	return strings.TrimSpace(output.String()), nil
}
