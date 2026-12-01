package cu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// sendJSON performs an authenticated request with a JSON body and accepts any 2xx response.
func (c *Client) sendJSON(ctx context.Context, method, endpoint string, body any) error {
	if c.bffCookie == "" {
		return errors.New("bff.cookie is required for authentication")
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to encode request body: %w", err)
	}

	req, err := c.prepareRequest(ctx, method, endpoint)
	if err != nil {
		return fmt.Errorf("failed to prepare request: %w", err)
	}

	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.executeRequest(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var apiErr APIError
		if err = json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
			return fmt.Errorf("HTTP %d: failed to decode error response", resp.StatusCode)
		}

		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, apiErr.Error())
	}

	return nil
}
