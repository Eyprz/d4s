package switcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type SwitcherResponse struct {
	Threads [][]SwitcherSwitchThread `json:"threads"`
}

type SwitcherSwapResponse struct {
	Threads []SwitcherSwapThread `json:"threads"`
}

type SwitcherSwitchThread struct {
	Src      string `json:"src"`
	IsActive bool   `json:"is_active"`
}

type SwitcherSwapThread struct {
	LCore  int  `json:"lcore"`
	Enable bool `json:"enable"`
}

func (c *Client) FetchStreamSwitch(ctx context.Context) ([]SwitcherSwitchThread, error) {
	endpoint := fmt.Sprintf("%s/show/stream_switch", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for switcher : %w", err)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed for switcher : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d for switcher ", resp.StatusCode)
	}

	var result SwitcherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode json from switcher : %w", err)
	}

	var flatThreads []SwitcherSwitchThread
	for _, threadGroup := range result.Threads {
		flatThreads = append(flatThreads, threadGroup...)
	}
	return flatThreads, nil
}

func (c *Client) FetchStreamSwap(ctx context.Context) ([]SwitcherSwapThread, error) {
	endpoint := fmt.Sprintf("%s/show/stream_swap", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for switcher : %w", err)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed for switcher : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d for switcher ", resp.StatusCode)
	}

	var result SwitcherSwapResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode json from switcher : %w", err)
	}
	return result.Threads, nil
}
