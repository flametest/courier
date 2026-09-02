package taskd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flametest/courier/internal/config"
)

const registerTimeout = 10 * time.Second

// Client registers email delivery tasks with taskd and looks them back up.
// taskd owns the retry/backoff loop: it POSTs the task's params to our
// execute callback and re-schedules on 5xx.
type Client struct {
	baseURL       string
	callbackURL   string
	taskName      string
	maxRetries    int
	callbackToken string
	hc            *http.Client
}

func NewClient(cfg config.TaskdConfig) *Client {
	return &Client{
		baseURL:       strings.TrimRight(cfg.BaseURL, "/"),
		callbackURL:   strings.TrimRight(cfg.CallbackBaseURL, "/") + "/v1/emails/execute",
		taskName:      cfg.TaskName,
		maxRetries:    cfg.MaxRetries,
		callbackToken: cfg.CallbackToken,
		hc:            &http.Client{Timeout: registerTimeout},
	}
}

type createTaskBody struct {
	Name       string         `json:"name"`
	RefID      string         `json:"ref_id"`
	Protocol   string         `json:"protocol"`
	Address    string         `json:"address"`
	Params     map[string]any `json:"params"`
	ExecTime   int64          `json:"exec_time"`
	MaxRetries int            `json:"max_retries"`
}

type taskDTO struct {
	ID     string `json:"id"`
	RefID  string `json:"ref_id"`
	Status string `json:"status"`
}

func emailRefID(logID string) string { return "email:" + logID }

// RegisterEmailTask registers a due-now taskd task that POSTs back to
// /v1/emails/execute with {"log_id": logID[, "token": ...]}. The ref_id is
// unique in taskd, so re-registering the same log is idempotent (a duplicate
// yields an error and the caller can fall back to FindTaskByRefID).
// NOTE: taskd's create-task handler binds the request body directly into
// CreateTaskReqBody, so the wire format is the flat task object (no
// {"body": ...} envelope).
func (c *Client) RegisterEmailTask(ctx context.Context, logID string) (string, error) {
	params := map[string]any{"log_id": logID}
	if c.callbackToken != "" {
		// Shared secret verified on the callback: taskd cannot carry custom
		// headers, so the token rides inside the params it echoes back.
		params["token"] = c.callbackToken
	}
	body := createTaskBody{
		Name:       c.taskName,
		RefID:      emailRefID(logID),
		Protocol:   "http",
		Address:    c.callbackURL,
		Params:     params,
		ExecTime:   time.Now().Unix(),
		MaxRetries: c.maxRetries,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/tasks", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("taskd register %s returned %d: %s",
			logID, resp.StatusCode, readBodySnippet(resp.Body, 256))
	}
	var task taskDTO
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return "", fmt.Errorf("decode taskd response: %w", err)
	}
	if task.ID == "" {
		return "", fmt.Errorf("taskd register %s returned an empty task id", logID)
	}
	return task.ID, nil
}

// FindTaskByRefID looks up an existing task by exact ref_id match (taskd's
// search endpoint matches loosely, so results are filtered client-side).
func (c *Client) FindTaskByRefID(ctx context.Context, logID string) (string, error) {
	refID := emailRefID(logID)
	listURL := fmt.Sprintf("%s/v1/tasks?search=%s&limit=20", c.baseURL, url.QueryEscape(refID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("taskd search returned %d", resp.StatusCode)
	}
	var out struct {
		Tasks []taskDTO `json:"tasks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	for _, t := range out.Tasks {
		if t.RefID == refID {
			return t.ID, nil
		}
	}
	return "", nil
}

// readBodySnippet reads up to n bytes of an error response for diagnostics.
// io.LimitReader instead of a single Read: one Read is not guaranteed to fill
// the buffer.
func readBodySnippet(r io.Reader, n int) string {
	body, _ := io.ReadAll(io.LimitReader(r, int64(n)))
	return string(body)
}
