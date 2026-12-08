package fmis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	URL  string
	HTTP *http.Client
}

func (c *Client) PostJournal(
	ctx context.Context,
	journal Journal,
) (string, error) {

	payload, err := json.Marshal(journal)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.URL,
		bytes.NewReader(payload),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	req.Header.Set(
		"Idempotency-Key",
		journal.BatchID,
	)

	resp, err := c.HTTP.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 ||
		resp.StatusCode >= 300 {

		return "", fmt.Errorf(
			"FMIS returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result struct {
		Reference string `json:"reference"`
	}

	if err := json.NewDecoder(
		resp.Body,
	).Decode(&result); err != nil {
		return "", err
	}

	if result.Reference == "" {
		return "", fmt.Errorf(
			"FMIS returned an empty reference",
		)
	}

	return result.Reference, nil
}
