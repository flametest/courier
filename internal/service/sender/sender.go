package sender

import (
	"context"
	"errors"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/vita/verrors"
)

// Message is a fully rendered email, ready for the provider.
type Message struct {
	FromEmail   string
	FromName    string
	ReplyTo     string
	ToEmails    []string
	CcEmails    []string
	BccEmails   []string
	Subject     string
	Content     string
	ContentType enum.ContentType
}

// EmailSender sends through one provider type. It returns the provider-side
// message id. Transient failures (network errors, throttling, 5xx) must be
// wrapped in RetryableError so the executor can leave the log row in init and
// let the taskd task retry; everything else is treated as permanent.
type EmailSender interface {
	ProviderType() string
	Send(ctx context.Context, msg Message, provider *model.EmailProvider) (string, error)
}

type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string { return e.Err.Error() }
func (e *RetryableError) Unwrap() error { return e.Err }

func IsRetryable(err error) bool {
	var re *RetryableError
	return errors.As(err, &re)
}

// router maps the provider type column to a sender implementation.
var router = map[string]EmailSender{
	string(enum.ProviderTypeSES):  NewSesSender(),
	string(enum.ProviderTypeSMTP): NewSmtpSender(),
}

func RouterGet(providerType enum.ProviderType) (EmailSender, error) {
	s, ok := router[string(providerType)]
	if !ok {
		return nil, verrors.BadRequestError("unsupported email provider type \"" + string(providerType) + "\"")
	}
	return s, nil
}
