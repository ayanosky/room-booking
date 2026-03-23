package conference

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client calls a real Conference Service over HTTP.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 3 * time.Second, // hard timeout per request
		},
	}
}

type createLinkRequest struct {
	BookingID string `json:"bookingId"`
}

type createLinkResponse struct {
	Link string `json:"link"`
}

func (c *Client) CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error) {
	body, err := json.Marshal(createLinkRequest{BookingID: bookingID.String()})
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		c.baseURL+"/conferences",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Network error, timeout, etc.
		log.Printf("[conference] request failed for booking %s: %v", bookingID, err)
		return "", fmt.Errorf("conference service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("[conference] unexpected status %d for booking %s", resp.StatusCode, bookingID)
		return "", fmt.Errorf("conference service returned status %d", resp.StatusCode)
	}

	var result createLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[conference] failed to decode response for booking %s: %v", bookingID, err)
		return "", fmt.Errorf("invalid response from conference service: %w", err)
	}
	if result.Link == "" {
		return "", fmt.Errorf("conference service returned empty link")
	}

	return result.Link, nil
}
