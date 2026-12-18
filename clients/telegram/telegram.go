package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"narasla_bot/lib/e"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	host     string
	basePath string
	client   http.Client
}

const (
	getUpdatesMethod  = "getUpdates"
	sendMessageMethod = "sendMessage"
)

func New(host string, token string) *Client {
	return &Client{
		host:     host,
		basePath: newBasePath(token),
		client:   http.Client{Timeout: 35 * time.Second},
	}
}

func newBasePath(token string) string {
	return "bot" + token
}

func (c *Client) Updates(ctx context.Context, offset int, limit int) ([]Update, error) {
	q := url.Values{}
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))
	q.Add("timeout", "25")

	data, err := c.doRequest(ctx, getUpdatesMethod, q)
	if err != nil {
		return nil, err
	}

	var res UpdatesResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, e.Wrap("failed to decode response", err)
	}

	if !res.Ok {
		return nil, fmt.Errorf("api error: %s", res.Description)
	}

	return res.Result, nil
}

func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	q := url.Values{}

	q.Add("chat_id", strconv.FormatInt(chatID, 10))
	q.Add("text", text)

	data, err := c.doRequest(ctx, sendMessageMethod, q)
	if err != nil {
		return e.Wrap("sendMessage doRequest fail", err)
	}

	var res APIResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return e.Wrap("failed to decode response", err)
	}

	if !res.Ok {
		return fmt.Errorf("api error: %s", res.Description)
	}

	return nil
}

// export function should be at the top of non export functions

func (c *Client) doRequest(ctx context.Context, method string, form url.Values) (data []byte, err error) {
	defer func() { err = e.Wrap(method+" request failed", err) }()

	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		// The request URL includes the bot token.
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			return nil, requestErr.Err
		}
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}
