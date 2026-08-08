package infrai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.infrai.cc"

type Client struct {
	baseURL   string
	apiKey    string
	http      *http.Client
	sleep     func(context.Context, time.Duration) error
	maxTries  int
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type capturePayload struct {
	Exception string `json:"exception"`
}

func NewClient() (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	return newClient(defaultBaseURL, key, &http.Client{Timeout: 15 * time.Second}), nil
}

func newClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		apiKey:   apiKey,
		http:     httpClient,
		maxTries: 4,
		sleep: func(ctx context.Context, delay time.Duration) error {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		},
	}
}

// CaptureError calls errors.capture and keeps one idempotency key across retries.
func (c *Client) CaptureError(ctx context.Context, exception, idempotencyKey string) error {
	payload, err := json.Marshal(capturePayload{Exception: exception})
	if err != nil {
		return fmt.Errorf("encode capture payload: %w", err)
	}

	for attempt := 0; attempt < c.maxTries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/errors/capture", bytes.NewReader(payload))
		if err != nil {
			return fmt.Errorf("build capture request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", idempotencyKey)

		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("send capture request: %w", err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read capture response: %w", readErr)
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt+1 < c.maxTries {
			if err := c.sleep(ctx, retryDelay(resp.Header.Get("Retry-After"), attempt)); err != nil {
				return err
			}
			continue
		}

		var result envelope
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("decode capture response (HTTP %d): %w", resp.StatusCode, err)
		}
		if !result.OK {
			return fmt.Errorf("capture rejected (HTTP %d): %s", resp.StatusCode, readableError(result.Error))
		}
		return nil
	}

	return errors.New("capture retry limit reached")
}

func retryDelay(header string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil {
		if delay := time.Until(at); delay > 0 {
			return delay
		}
	}
	return time.Duration(1<<attempt) * 500 * time.Millisecond
}

func readableError(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "request was not accepted"
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return string(raw)
}
