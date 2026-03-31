package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"goclient/model"
)

// Client - HTTP-клиент для работы с API
type Client struct {
	baseURL string
	client  *http.Client
}

// NewClient создаёт нового клиента
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// FetchPosts получает список постов с API
func (c *Client) FetchPosts(limit int) ([]model.Post, error) {
	url := fmt.Sprintf("%s/posts?limit=%d", c.baseURL, limit)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var posts []model.Post
	if err := json.Unmarshal(body, &posts); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return posts, nil
}
