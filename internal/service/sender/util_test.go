package sender

import (
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	log "github.com/flametest/vita/vlog"
)

// vlog is process-global and nil until initialized; classifySesError logs a
// warning on its fallback path, so tests must install a logger first.
func TestMain(m *testing.M) {
	log.InitLogger(log.ZerologType, "sender-test", log.ErrorLevel)
	os.Exit(m.Run())
}

func TestEncodeDisplayName(t *testing.T) {
	cases := map[string]string{
		"":            "",
		"Courier":     "Courier", // ASCII passes through
		"Courier Bot": "Courier Bot",
		"张三":          "=?UTF-8?B?" + base64Encode("张三") + "?=",
		"Équipe café": "=?UTF-8?B?" + base64Encode("Équipe café") + "?=",
	}
	for in, want := range cases {
		if got := encodeDisplayName(in); got != want {
			t.Errorf("encodeDisplayName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatAddress(t *testing.T) {
	if got := formatAddress("张三", "a@b.com"); got != "=?UTF-8?B?"+base64Encode("张三")+"?= <a@b.com>" {
		t.Errorf("non-ASCII display name not encoded: %q", got)
	}
	if got := formatAddress("", "a@b.com"); got != "a@b.com" {
		t.Errorf("empty name should be bare address, got %q", got)
	}
	if got := formatAddress("Bot", "a@b.com"); got != "Bot <a@b.com>" {
		t.Errorf("ASCII name should pass through, got %q", got)
	}
}

func TestClassifySmtpCommandError(t *testing.T) {
	smtp421 := &textproto.Error{Code: 421, Msg: "service unavailable"}
	if err := classifySmtpCommandError(smtp421); !IsRetryable(err) {
		t.Errorf("4xx reply must be retryable, got %v", err)
	}
	smtp550 := &textproto.Error{Code: 550, Msg: "mailbox unavailable"}
	if err := classifySmtpCommandError(smtp550); IsRetryable(err) {
		t.Errorf("5xx rejection must be permanent, got %v", err)
	}
	var netErr net.Error = &net.DNSError{Err: "no such host", IsTimeout: false}
	if err := classifySmtpCommandError(netErr); !IsRetryable(err) {
		t.Errorf("network error must be retryable, got %v", err)
	}
}

func TestBuildMimeMessage(t *testing.T) {
	msg := Message{
		FromName:    "张三",
		FromEmail:   "noreply@courier.test",
		ReplyTo:     "support@courier.test",
		ToEmails:    []string{"a@b.com", "c@d.com"},
		CcEmails:    []string{"cc@b.com"},
		ContentType: enum.ContentTypeHTML,
		Subject:     "欢迎",
		Content:     "<h1>hi</h1>",
	}
	out := string(buildMimeMessage(msg, "<mid@courier>"))
	for _, want := range []string{
		"From: =?UTF-8?B?" + base64Encode("张三") + "?= <noreply@courier.test>\r\n",
		"To: a@b.com, c@d.com\r\n",
		"Cc: cc@b.com\r\n",
		"Reply-To: support@courier.test\r\n",
		"Subject: =?UTF-8?B?" + base64Encode("欢迎") + "?=\r\n",
		"Message-ID: <mid@courier>\r\n",
		"Content-Type: text/html; charset=UTF-8\r\n",
		"\r\n<h1>hi</h1>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("mime message missing %q;\ngot:\n%s", want, out)
		}
	}
	// The dot-termination belongs to smtp.DataCloser, not the message body.
	if strings.HasSuffix(strings.TrimRight(out, "\r\n"), "\n.") {
		t.Error("message body must not embed the SMTP dot terminator")
	}

	msg.ContentType = enum.ContentTypeText
	if out := string(buildMimeMessage(msg, "<mid@courier>")); !strings.Contains(out, "text/plain; charset=UTF-8") {
		t.Error("text content type must switch to text/plain")
	}
}

// SmtpSender.Send validation: missing host fails fast (non-retryable config error).
func TestSmtpSendMissingHost(t *testing.T) {
	s := NewSmtpSender()
	_, err := s.Send(t.Context(), Message{ToEmails: []string{"a@b.com"}}, &model.EmailProvider{
		Provider: enum.ProviderTypeSMTP, Credentials: map[string]string{}},
	)
	if err == nil {
		t.Fatal("expected error for missing smtp host")
	}
	if IsRetryable(err) {
		t.Errorf("missing host is a config error, not retryable: %v", err)
	}
	if !strings.Contains(err.Error(), "host") {
		t.Errorf("error should mention host: %v", err)
	}
}

func TestSmtpUnsupportedEncryption(t *testing.T) {
	s := NewSmtpSender()
	_, err := s.Send(t.Context(), Message{ToEmails: []string{"a@b.com"}}, &model.EmailProvider{
		Provider: enum.ProviderTypeSMTP,
		Credentials: map[string]string{
			"host": "127.0.0.1", "port": "25", "encryption": "carrier-pigeon",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported smtp encryption") {
		t.Fatalf("expected unsupported-encryption error, got %v", err)
	}
}

func TestRetryableErrorWrapping(t *testing.T) {
	inner := fmt.Errorf("boom")
	wrapped := &RetryableError{Err: inner}
	if !IsRetryable(wrapped) {
		t.Error("IsRetryable must detect RetryableError")
	}
	if !errors.Is(wrapped, inner) {
		t.Error("RetryableError must unwrap to its cause")
	}
	if IsRetryable(errors.New("plain")) {
		t.Error("plain errors are not retryable")
	}
}

var _ = time.Second
