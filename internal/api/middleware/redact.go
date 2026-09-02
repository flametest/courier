package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// RawBodyKey is the echo-context key under which SanitizeProviderSecrets
// stashes the original (unredacted) request body for the handlers.
const RawBodyKey = "courier.raw_body"

// redactedValue replaces the value of any sensitive key found while walking
// the request JSON.
const redactedValue = "[REDACTED]"

// sensitiveKeys are the JSON keys whose values must never reach the access
// log: provider credentials are write-only in the API surface, so the log
// pipeline must not become a second, readable copy of them.
var sensitiveKeys = map[string]struct{}{
	"api_key":           {},
	"credentials":       {},
	"password":          {},
	"secret_access_key": {},
	"access_key_id":     {},
	"secret":            {},
	"token":             {},
}

// SanitizeProviderSecrets must be registered with echo's Pre (it has to run
// before vita's APILogMiddleware, which snapshots the request body into the
// access log): for provider create/edit requests and the execute callback it
// swaps the request body for a redacted copy and stashes the original under
// RawBodyKey, so the log records no secrets while bindBody still binds the
// real payload (the execute body carries the callback shared secret).
func SanitizeProviderSecrets() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			if req.Method != http.MethodPost || !isSensitivePath(req.URL.Path) || req.Body == nil {
				return next(c)
			}
			raw, err := io.ReadAll(req.Body)
			_ = req.Body.Close()
			if err != nil || len(raw) == 0 {
				req.Body = io.NopCloser(bytes.NewReader(raw))
				return next(c)
			}
			c.Set(RawBodyKey, raw)
			req.Body = io.NopCloser(bytes.NewReader(redactJSON(raw)))
			return next(c)
		}
	}
}

// isSensitivePath matches request paths whose bodies may carry secrets:
// /v1/email-providers and every action below it (create, /:id/edit), plus the
// /v1/emails/execute callback (its params include the shared callback token
// when one is configured). Pre middleware runs before routing, so prefix
// matching is all that is available; the prefix must end at a path boundary
// so /v1/email-providersfoo is not caught.
func isSensitivePath(path string) bool {
	for _, prefix := range []string{"/v1/email-providers", "/v1/emails/execute"} {
		if strings.HasPrefix(path, prefix) &&
			(len(path) == len(prefix) || path[len(prefix)] == '/') {
			return true
		}
	}
	return false
}

// redactJSON deep-walks a JSON document and replaces the value of every
// sensitive key. Malformed or non-object JSON is returned unchanged — the
// binder will reject it with a 400 anyway.
func redactJSON(raw []byte) []byte {
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return raw
	}
	redacted, ok := redactValue(doc)
	if !ok {
		return raw
	}
	out, err := json.Marshal(redacted)
	if err != nil {
		return raw
	}
	return out
}

// redactValue returns a copy of v with sensitive values replaced; ok is false
// when nothing changed, letting the caller skip a re-marshal.
func redactValue(v any) (any, bool) {
	switch t := v.(type) {
	case map[string]any:
		changed := false
		out := make(map[string]any, len(t))
		for k, val := range t {
			if _, hit := sensitiveKeys[strings.ToLower(k)]; hit {
				out[k] = redactedValue
				changed = true
				continue
			}
			replaced, childChanged := redactValue(val)
			out[k] = replaced
			changed = changed || childChanged
		}
		return out, changed
	case []any:
		changed := false
		out := make([]any, len(t))
		for i, val := range t {
			replaced, childChanged := redactValue(val)
			out[i] = replaced
			changed = changed || childChanged
		}
		return out, changed
	default:
		return v, false
	}
}
