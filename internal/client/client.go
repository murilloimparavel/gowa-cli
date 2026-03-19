package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/murilloimparavel/gowa-cli/internal/auth"
	"github.com/murilloimparavel/gowa-cli/internal/config"
	"github.com/murilloimparavel/gowa-cli/internal/safety"
)

type APIResponse struct {
	Status  int             `json:"status"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Results json.RawMessage `json:"results"`
}

type Client struct {
	http      *http.Client
	baseURL   string
	auth      *auth.Auth
	deviceID  string
	statePath string
}

func New(cfg *config.Config, a *auth.Auth, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Client{
		http: &http.Client{
			Timeout: timeout,
		},
		baseURL:   strings.TrimRight(cfg.APIUrl(), "/"),
		auth:      a,
		deviceID:  cfg.DeviceID(),
		statePath: safety.DefaultStatePath(),
	}
}

func (c *Client) SetDeviceID(id string) {
	c.deviceID = id
}

func (c *Client) Get(path string, params url.Values) (*APIResponse, error) {
	u := c.buildURL(path, params)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

func (c *Client) Post(path string, body interface{}) (*APIResponse, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.buildURL(path, nil), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c *Client) PostMultipart(path string, fields map[string]string, files map[string]string) (*APIResponse, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	for key, val := range fields {
		if err := w.WriteField(key, val); err != nil {
			return nil, fmt.Errorf("writing field %s: %w", key, err)
		}
	}

	for fieldName, filePath := range files {
		f, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("opening file %s: %w", filePath, err)
		}

		part, err := w.CreateFormFile(fieldName, filepath.Base(filePath))
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("creating form file %s: %w", fieldName, err)
		}

		if _, err := io.Copy(part, f); err != nil {
			f.Close()
			return nil, fmt.Errorf("copying file %s: %w", filePath, err)
		}
		f.Close()
	}

	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.buildURL(path, nil), &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.do(req)
}

func (c *Client) Delete(path string) (*APIResponse, error) {
	req, err := http.NewRequest(http.MethodDelete, c.buildURL(path, nil), nil)
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

func (c *Client) Do(method, path string, body io.Reader, contentType string) (*APIResponse, error) {
	req, err := http.NewRequest(method, c.buildURL(path, nil), body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.do(req)
}

func (c *Client) do(req *http.Request) (*APIResponse, error) {
	if c.auth.IsAuthenticated() {
		req.Header.Set("Authorization", c.auth.BasicAuthHeader())
	}
	if c.deviceID != "" {
		req.Header.Set("X-Device-Id", c.deviceID)
	}

	// Rate limit check + record for send operations — BEFORE the HTTP request.
	// CheckAndRecordSend is atomic (single lock) to prevent TOCTOU races.
	isSend := req.Method == http.MethodPost && strings.Contains(req.URL.Path, "/send/")
	if isSend {
		if err := safety.CheckAndRecordSend(c.statePath); err != nil {
			return nil, &CLIError{
				Type:     "rate_limit",
				Code:     6,
				Message:  err.Error(),
				Recovery: "This limit protects your WhatsApp account from being banned",
			}
		}
	}

	// POST /send/* must NOT retry to avoid duplicate WhatsApp messages
	maxAttempts := 3
	if isSend {
		maxAttempts = 1
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = ConnectionError(c.baseURL, err)
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("reading response: %w", err)
			continue
		}

		var apiResp APIResponse
		if err := json.Unmarshal(respBody, &apiResp); err != nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return &APIResponse{
					Status:  resp.StatusCode,
					Code:    "SUCCESS",
					Results: respBody,
				}, nil
			}
			return nil, &CLIError{
				Type:    "parse_error",
				Code:    1,
				Message: fmt.Sprintf("Cannot parse server response (HTTP %d)", resp.StatusCode),
			}
		}

		if apiResp.Status == 0 {
			apiResp.Status = resp.StatusCode
		}

		if cliErr := FromHTTPStatus(apiResp.Status, apiResp.Message); cliErr != nil {
			if apiResp.Status >= 500 && attempt < maxAttempts-1 {
				lastErr = cliErr
				continue
			}
			return nil, cliErr
		}

		return &apiResp, nil
	}

	return nil, lastErr
}

func (c *Client) buildURL(path string, params url.Values) string {
	u := c.baseURL + path
	if params != nil && len(params) > 0 {
		u += "?" + params.Encode()
	}
	return u
}
