package encap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type EncapResponse struct {
	Threads []EncapThread `json:"threads"`
}

type EncapThread struct {
	Action []EncapAction `json:"action"`
}

type EncapAction struct {
	Addr string   `json:"addr"`
	Segs []string `json:"segs"`
}

type EncapAddRequest struct {
	Routes []EncapRoute `json:"routes"`
}

type EncapRoute struct {
	Addr string   `json:"addr"`
	Segs []string `json:"segs"`
}

func (c *Client) FetchSegmentList(ctx context.Context) ([]EncapAction, error) {
	endpoint := fmt.Sprintf("%s/show/srv6_h_encaps", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for encap : %w", err)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed for encap : %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d for encap ", resp.StatusCode)
	}
	var result EncapResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode json from encap : %w", err)
	}

	if len(result.Threads) == 0 {
		return nil, fmt.Errorf("no threads found in response for encap endpoint:%s", c.BaseURL)
	}
	if len(result.Threads[0].Action) == 0 {
		return nil, fmt.Errorf("no actions found in thread for encap endpoint:%s", c.BaseURL)
	}
	return result.Threads[0].Action, nil
}

func (c *Client) PostRoutes(ctx context.Context, routes []EncapRoute) error {
	endpoint := fmt.Sprintf("%s/config/srv6_h_encaps/add", c.BaseURL)
	reqBody := EncapAddRequest{Routes: routes}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal json for encap %s : %w", c.BaseURL, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request for encap %s : %w", c.BaseURL, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed for encap %s : %w", c.BaseURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code %d for encap %s : %s", resp.StatusCode, c.BaseURL, string(jsonData))
	}
	return nil
}
