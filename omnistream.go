// Package omnistream is the universal OmniStream SDK for Go. One Omni key reaches
// every API on the marketplace.
//
//	omni := omnistream.New("omni_live_...")
//	status, err := omni.Call("skinapi", "status", nil, nil)
//	items, err := omni.Call("skinapi", "items-search", map[string]string{"q": "ak 47"}, nil)
package omnistream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBase is the hosted OmniStream gateway.
const DefaultBase = "https://grid.skinvaults.online"

// Error is returned for gateway, upstream, or network failures.
type Error struct {
	Code    string
	Message string
	Status  int
}

func (e *Error) Error() string { return fmt.Sprintf("[%s] %s", e.Code, e.Message) }

// Client calls the OmniStream marketplace proxy with one Omni key.
type Client struct {
	token string
	base  string
	http  *http.Client
}

// New creates a client against the hosted gateway.
func New(token string) *Client { return WithBase(token, DefaultBase) }

// WithBase creates a client against a specific gateway base URL.
func WithBase(token, base string) *Client {
	return &Client{
		token: token,
		base:  strings.TrimRight(base, "/"),
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

// Call invokes any marketplace API. params become query-string values; a non-nil
// body switches the request to POST. The returned RawMessage is the JSON payload.
func (c *Client) Call(slug, operation string, params map[string]string, body interface{}) (json.RawMessage, error) {
	endpoint := fmt.Sprintf("%s/v1/call/%s/%s", c.base, slug, operation)
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		method = http.MethodPost
		payload, err := json.Marshal(map[string]interface{}{"body": body})
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-omni-key", c.token)
	req.Header.Set("accept", "application/json")
	if body != nil {
		req.Header.Set("content-type", "application/json")
	}
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &Error{Code: "network", Message: err.Error()}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &envelope)

	if resp.StatusCode >= 400 {
		if envelope.Error != nil {
			return nil, &Error{Code: envelope.Error.Code, Message: envelope.Error.Message, Status: resp.StatusCode}
		}
		return nil, &Error{Code: fmt.Sprintf("%d", resp.StatusCode), Message: "Request failed", Status: resp.StatusCode}
	}
	if envelope.Data != nil {
		return envelope.Data, nil
	}
	return raw, nil
}
