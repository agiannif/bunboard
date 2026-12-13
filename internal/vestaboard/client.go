// Package vestaboard is a minimal client for the Vestaboard Cloud API.
package vestaboard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/agiannif/bunboard/internal/board"
)

var (
	ErrMuted = errors.New("vestaboard is muted (installables paused)")
	ErrBlank = errors.New("refusing to send a blank message")
)

// maxErrorBody caps how much of an error response ends up in log lines.
const maxErrorBody = 200

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(token string) *Client {
	return &Client{
		BaseURL: "https://cloud.vestaboard.com/",
		Token:   token,
		HTTP:    &http.Client{Timeout: 10 * time.Second},
	}
}

// Read returns what is currently on the board. The API returns the layout
// as a JSON-encoded string inside the JSON response.
func (c *Client) Read(ctx context.Context) (board.Grid, error) {
	body, err := c.do(ctx, http.MethodGet, nil)
	if err != nil {
		return board.Grid{}, fmt.Errorf("read board: %w", err)
	}
	var resp struct {
		CurrentMessage struct {
			Layout string `json:"layout"`
		} `json:"currentMessage"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return board.Grid{}, fmt.Errorf("read board: parse response: %w", err)
	}
	if resp.CurrentMessage.Layout == "" {
		return board.Grid{}, errors.New("read board: response has no current message layout")
	}
	var rows [][]int
	if err := json.Unmarshal([]byte(resp.CurrentMessage.Layout), &rows); err != nil {
		return board.Grid{}, fmt.Errorf("read board: parse layout: %w", err)
	}
	g, err := board.FromInts(rows)
	if err != nil {
		return board.Grid{}, fmt.Errorf("read board: %w", err)
	}
	return g, nil
}

// Write puts g on the board. It never forces past quiet hours or mute.
func (c *Client) Write(ctx context.Context, g board.Grid) error {
	if g.IsBlank() {
		return ErrBlank
	}
	payload, err := json.Marshal(map[string][][]int{"characters": g.Ints()})
	if err != nil {
		return err
	}
	if _, err := c.do(ctx, http.MethodPost, payload); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method string, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Vestaboard-Token", c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusLocked {
		return nil, ErrMuted
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if len(body) > maxErrorBody {
			body = body[:maxErrorBody]
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(body))
	}
	return body, nil
}
