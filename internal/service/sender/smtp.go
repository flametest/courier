package sender

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/google/uuid"
)

const smtpDialTimeout = 30 * time.Second
const smtpIOTimeout = 60 * time.Second

// SmtpSender sends via a plain SMTP server (useful for local MailHog-style
// testing and self-hosted relays). Credentials map:
// {"host","port","username","password","encryption":"none|starttls|ssl"}.
type SmtpSender struct{}

func NewSmtpSender() *SmtpSender { return &SmtpSender{} }

func (s *SmtpSender) ProviderType() string { return string(enum.ProviderTypeSMTP) }

func (s *SmtpSender) Send(ctx context.Context, msg Message, provider *model.EmailProvider) (string, error) {
	creds := provider.Credentials
	host := creds["host"]
	if host == "" {
		return "", errors.New("smtp credentials.host is required")
	}
	port := creds["port"]
	if port == "" {
		port = "587"
	}
	encryption := strings.ToLower(creds["encryption"])
	if encryption == "" {
		encryption = "starttls"
	}
	// Validate before dialing: an unsupported encryption value is a config
	// error, and dialing first would misreport it as a retryable network error.
	switch encryption {
	case "ssl", "tls", "starttls", "none":
	default:
		return "", fmt.Errorf("unsupported smtp encryption %q (use none, starttls or ssl)", creds["encryption"])
	}

	addr := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp", addr, smtpDialTimeout)
	if err != nil {
		return "", &RetryableError{Err: fmt.Errorf("dial smtp %s: %w", addr, err)}
	}
	deadline := time.Now().Add(smtpIOTimeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)

	switch encryption {
	case "ssl", "tls":
		conn = tls.Client(conn, &tls.Config{ServerName: host})
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return "", &RetryableError{Err: fmt.Errorf("smtp handshake: %w", err)}
	}
	defer func() { _ = client.Close() }()

	if encryption == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
				return "", &RetryableError{Err: fmt.Errorf("smtp starttls: %w", err)}
			}
		}
	}

	if username, password := creds["username"], creds["password"]; username != "" {
		// PLAIN over a plaintext connection would leak credentials; only allow
		// it for loopback relays (matches net/smtp's own stance).
		if encryption == "none" && !isLoopback(host) {
			return "", errors.New("smtp auth requires TLS (set encryption to starttls or ssl)")
		}
		auth := smtp.PlainAuth("", username, password, host)
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return "", &RetryableError{Err: fmt.Errorf("smtp auth: %w", err)}
			}
		}
	}

	if err := client.Mail(msg.FromEmail); err != nil {
		return "", classifySmtpCommandError(err)
	}
	for _, rcpt := range append(append([]string{}, msg.ToEmails...), msg.CcEmails...) {
		if rcpt == "" {
			continue
		}
		if err := client.Rcpt(rcpt); err != nil {
			return "", classifySmtpCommandError(err)
		}
	}
	for _, rcpt := range msg.BccEmails {
		if rcpt == "" {
			continue
		}
		if err := client.Rcpt(rcpt); err != nil {
			return "", classifySmtpCommandError(err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return "", &RetryableError{Err: fmt.Errorf("smtp data: %w", err)}
	}
	messageID := fmt.Sprintf("<%s@courier>", uuid.NewString())
	if _, err := w.Write(buildMimeMessage(msg, messageID)); err != nil {
		return "", &RetryableError{Err: fmt.Errorf("smtp write: %w", err)}
	}
	if err := w.Close(); err != nil {
		return "", &RetryableError{Err: fmt.Errorf("smtp write: %w", err)}
	}
	if err := client.Quit(); err != nil {
		// The message was already handed over; a failed QUIT is not a failure.
		_ = client.Close()
	}
	return messageID, nil
}

func buildMimeMessage(msg Message, messageID string) []byte {
	contentType := "text/html; charset=UTF-8"
	if msg.ContentType == enum.ContentTypeText {
		contentType = "text/plain; charset=UTF-8"
	}
	var b strings.Builder
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString(fmt.Sprintf("From: %s\r\n", formatAddress(msg.FromName, msg.FromEmail)))
	if len(msg.ToEmails) > 0 {
		b.WriteString("To: " + strings.Join(msg.ToEmails, ", ") + "\r\n")
	}
	if len(msg.CcEmails) > 0 {
		b.WriteString("Cc: " + strings.Join(msg.CcEmails, ", ") + "\r\n")
	}
	if msg.ReplyTo != "" {
		b.WriteString("Reply-To: " + msg.ReplyTo + "\r\n")
	}
	b.WriteString("Subject: " + mimeEncodeHeader(msg.Subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Message-ID: " + messageID + "\r\n")
	b.WriteString("Content-Type: " + contentType + "\r\n")
	b.WriteString("\r\n")
	b.WriteString(msg.Content)
	// The terminating "." is written by smtp.DataCloser.Close(); do not add it here.
	return []byte(b.String())
}

// mimeEncodeHeader keeps non-ASCII subjects RFC 2047 compliant.
func mimeEncodeHeader(s string) string {
	if s == "" || isASCII(s) {
		return s
	}
	return "=?UTF-8?B?" + base64Encode(s) + "?="
}

func formatAddress(name, email string) string {
	if name == "" {
		return email
	}
	return fmt.Sprintf("%s <%s>", encodeDisplayName(name), email)
}

func isLoopback(host string) bool {
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback() || host == "localhost"
}

// classifySmtpCommandError treats 4xx replies and transport failures as
// retryable, 5xx rejections as permanent.
func classifySmtpCommandError(err error) error {
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		if protoErr.Code >= 400 && protoErr.Code < 500 {
			return &RetryableError{Err: err}
		}
		return err
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return &RetryableError{Err: err}
	}
	return &RetryableError{Err: err}
}
