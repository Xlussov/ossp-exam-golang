package network

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
)

type Client struct {
	URL     string
	Timeout time.Duration
}

func New() *Client {
	return &Client{
		URL:     "https://ipinfo.io/json",
		Timeout: 8 * time.Second,
	}
}

func (c *Client) Run(ctx context.Context, metrics chan<- models.Metrics) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return fmt.Errorf("ipinfo request: %w", err)
	}

	client := http.Client{Timeout: c.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ipinfo fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ipinfo status: %s", resp.Status)
	}

	var payload struct {
		IP       string `json:"ip"`
		Org      string `json:"org"`
		Country  string `json:"country"`
		Region   string `json:"region"`
		Timezone string `json:"timezone"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return fmt.Errorf("ipinfo decode: %w", err)
	}

	select {
	case metrics <- models.Metrics{
		HasNetwork: true,
		ExternalIP: payload.IP,
		ISP:        payload.Org,
		Country:    payload.Country,
		Region:     payload.Region,
		Timezone:   payload.Timezone,
	}:
	default:
	}
	return nil
}
