package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

)

// Location is a tool that retrieves the device's approximate geographic location.
type Location struct{}

func (l *Location) Name() string {
	return "get_location"
}

func (l *Location) Description() string {
	return "获取当前设备所在的城市的大致位置"
}

func (l *Location) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}

func (l *Location) Execute(ctx context.Context, args string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://ip-api.com/json/", nil)
	if err != nil {
		return "", fmt.Errorf("create location request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取位置失败: %w", err)
	}
	defer resp.Body.Close()

	var result IPAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode location response: %w", err)
	}

	return result.Format(), nil
}
