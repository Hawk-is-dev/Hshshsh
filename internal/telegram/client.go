// Package telegram Bot API se baat karta hai.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	token string
	http  *http.Client
}

func New(token string) *Client {
	return &Client{token: token, http: &http.Client{Timeout: 70 * time.Second}}
}

type APIError struct {
	Code       int
	Text       string
	RetryAfter int
}

func (e *APIError) Error() string { return fmt.Sprintf("telegram %d: %s", e.Code, e.Text) }

type Chat struct {
	ID int64 `json:"id"`
}

type Message struct {
	ID       int64  `json:"message_id"`
	Chat     Chat   `json:"chat"`
	Text     string `json:"text"`
	ThreadID int64  `json:"message_thread_id"`
	IsTopic  bool   `json:"is_topic_message"`
}

type Update struct {
	ID      int64    `json:"update_id"`
	Message *Message `json:"message"`
}

// Call ek API method chalata hai. FloodWait aane par ek baar ruk kar dobara try karta hai.
func (c *Client) Call(ctx context.Context, method string, params, out any) error {
	err := c.do(ctx, method, params, out)
	var ae *APIError
	if errors.As(err, &ae) && ae.Code == 429 && ae.RetryAfter <= 30 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(ae.RetryAfter) * time.Second):
		}
		return c.do(ctx, method, params, out)
	}
	return err
}

// redact error message se token hata deta hai, taaki logs mein na aaye.
func (c *Client) redact(err error) error {
	return errors.New(strings.ReplaceAll(err.Error(), c.token, "<token>"))
}

func (c *Client) do(ctx context.Context, method string, params, out any) error {
	body, err := json.Marshal(params)
	if err != nil {
		return err
	}
	url := "https://api.telegram.org/bot" + c.token + "/" + method
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return c.redact(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return c.redact(err)
	}
	defer res.Body.Close()
	var r struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		ErrorCode   int             `json:"error_code"`
		Description string          `json:"description"`
		Parameters  struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return fmt.Errorf("%s: jawab padh nahi paaye: %w", method, err)
	}
	if !r.OK {
		return &APIError{r.ErrorCode, r.Description, r.Parameters.RetryAfter}
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}
