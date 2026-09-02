package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRedactJSONDeepWalk(t *testing.T) {
	raw := []byte(`{"body":{"name":"ses-1","api_key":"AKIA-SECRET",
		"credentials":{"secret_access_key":"TOP","region":"us-east-1"},
		"options":{"region":"us-east-1","pool":2}},
		"password":"p","nested":[{"token":"t","ok":1}]}`)
	out := redactJSON(raw)

	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("redacted body is not valid JSON: %v", err)
	}
	body := doc["body"].(map[string]any)
	if body["api_key"] != redactedValue {
		t.Errorf("api_key not redacted: %v", body["api_key"])
	}
	// The credentials object is replaced wholesale — its exact shape is the
	// secret, and a per-field redaction could still leak key names/structure.
	if body["credentials"] != redactedValue {
		t.Errorf("credentials not fully redacted: %v", body["credentials"])
	}
	opts := body["options"].(map[string]any)
	if opts["region"] != "us-east-1" || opts["pool"].(float64) != 2 {
		t.Errorf("non-sensitive nested object must survive: %v", opts)
	}
	if body["name"] != "ses-1" {
		t.Errorf("non-sensitive key must survive: %v", body["name"])
	}
	if doc["password"] != redactedValue {
		t.Errorf("password not redacted: %v", doc["password"])
	}
	nested := doc["nested"].([]any)[0].(map[string]any)
	if nested["token"] != redactedValue {
		t.Errorf("token inside array not redacted: %v", nested["token"])
	}
	if nested["ok"].(float64) != 1 {
		t.Errorf("non-sensitive key inside array must survive: %v", nested["ok"])
	}
}

func TestRedactJSONMalformedPassthrough(t *testing.T) {
	raw := []byte("not json at all")
	if out := redactJSON(raw); !bytes.Equal(out, raw) {
		t.Errorf("malformed body must pass through unchanged, got %s", out)
	}
}

func TestIsSensitivePath(t *testing.T) {
	cases := map[string]bool{
		"/v1/email-providers":        true,
		"/v1/email-providers/x/edit": true,
		"/v1/email-providers/list":   true,
		"/v1/emails/execute":         true,
		"/v1/email-providersfoo":     false, // prefix must end at a path boundary
		"/v1/email-templates":        false,
		"/v1/emails/send":            false,
		"/v1/email-logs/list":        false,
	}
	for path, want := range cases {
		if got := isSensitivePath(path); got != want {
			t.Errorf("isSensitivePath(%q) = %v, want %v", path, got, want)
		}
	}
}

// The middleware must (a) hand the redacted copy to whatever reads the body
// downstream (the access-log layer), and (b) stash the original for bindBody.
func TestSanitizeStashesRawAndSwapsBody(t *testing.T) {
	e := echo.New()
	var seenByDownstream string
	var rawSeen []byte
	e.Pre(SanitizeProviderSecrets())
	e.POST("/v1/email-providers", func(c echo.Context) error {
		b, _ := io.ReadAll(c.Request().Body)
		seenByDownstream = string(b)
		rawSeen, _ = c.Get(RawBodyKey).([]byte)
		return c.NoContent(http.StatusNoContent)
	})

	secret := `{"body":{"name":"p","api_key":"AKIA-SECRET"}}`
	req := httptest.NewRequest(http.MethodPost, "/v1/email-providers", strings.NewReader(secret))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if strings.Contains(seenByDownstream, "AKIA-SECRET") {
		t.Errorf("downstream saw the secret: %s", seenByDownstream)
	}
	if !strings.Contains(seenByDownstream, redactedValue) {
		t.Errorf("downstream body lacks redaction marker: %s", seenByDownstream)
	}
	if string(rawSeen) != secret {
		t.Errorf("stashed raw body mismatch: %s", rawSeen)
	}
}

// Non-sensitive paths must not be touched: no stash, body readable as-is.
func TestSanitizeSkipsOtherPaths(t *testing.T) {
	e := echo.New()
	var stashed bool
	var body string
	e.Pre(SanitizeProviderSecrets())
	e.POST("/v1/emails/send", func(c echo.Context) error {
		_, ok := c.Get(RawBodyKey).([]byte)
		stashed = ok
		b, _ := io.ReadAll(c.Request().Body)
		body = string(b)
		return c.NoContent(http.StatusNoContent)
	})

	payload := `{"body":{"template_id":"abc"}}`
	req := httptest.NewRequest(http.MethodPost, "/v1/emails/send", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if stashed {
		t.Error("non-sensitive path must not stash a raw body")
	}
	if body != payload {
		t.Errorf("body was modified on a non-sensitive path: %s", body)
	}
}
