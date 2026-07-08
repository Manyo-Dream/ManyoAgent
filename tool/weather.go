package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"manyoagent/domain"
)

type Weather struct{}

func (w *Weather) Name() string        { return "get_weather" }
func (w *Weather) Description() string { return "获取指定位置的天气情况" }

func (w *Weather) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"city": map[string]any{
				"type":        "string",
				"description": "城市名称，如上海、北京",
			},
		},
		"required": []string{"city"},
	}
}

func (w *Weather) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		City string `json:"city"`
	}](args)
	if err != nil {
		return "", err
	}

	apiURL := fmt.Sprintf("https://wttr.in/%s?format=j1", url.QueryEscape(params.City))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("create weather request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("weather API request: %w", err)
	}
	defer resp.Body.Close()

	var wttr WttrResponse
	if err := json.NewDecoder(resp.Body).Decode(&wttr); err != nil {
		return "", fmt.Errorf("decode weather response: %w", err)
	}

	return wttr.Format(params.City), nil
}
