package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/flametest/courier/internal/api/middleware"
	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"github.com/labstack/echo/v4"
)

type EmailSendHandler struct {
	sendService   service.EmailSendService
	callbackToken string
}

func NewEmailSendHandler(sendService service.EmailSendService, callbackToken string) *EmailSendHandler {
	return &EmailSendHandler{sendService: sendService, callbackToken: callbackToken}
}

// SendEmail accepts an async send request and returns the log id immediately.
func (h *EmailSendHandler) SendEmail(c echo.Context) error {
	req := &dto.SendEmailReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	resp, err := h.sendService.SendEmail(c.Request().Context(), &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, resp)
}

// ExecuteEmail is the taskd callback: taskd POSTs the task params here and
// maps the HTTP status back onto the task state machine — 200 terminal,
// 503 retry with backoff, 404 dead.
func (h *EmailSendHandler) ExecuteEmail(c echo.Context) error {
	// Shared-secret gate: taskd cannot send custom headers, so the token
	// rides inside the task params. Without the check any internal caller
	// could trigger a delivery by guessing a log id. 401 (not 503) so taskd
	// does not retry forged callbacks. Disabled when no token is configured.
	body := &dto.ExecuteEmailBody{}
	// The execute body is redacted in the log pipeline (token), so bind from
	// the stashed original when present.
	var bindErr error
	if raw, ok := c.Get(middleware.RawBodyKey).([]byte); ok {
		bindErr = json.Unmarshal(raw, body)
	} else {
		bindErr = (&echo.DefaultBinder{}).BindBody(c, body)
	}
	if bindErr != nil {
		return verrors.BadRequestError(bindErr.Error())
	}
	if err := dto.Validate(body); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	if h.callbackToken != "" &&
		subtle.ConstantTimeCompare([]byte(body.Token), []byte(h.callbackToken)) != 1 {
		return verrors.UnauthorizedError("invalid execute callback token")
	}
	outcome, err := h.sendService.ExecuteEmail(c.Request().Context(), body.LogID)
	if err != nil {
		return err
	}
	switch outcome {
	case service.ExecuteNotFound:
		return verrors.NotFoundError("email log " + body.LogID + " not found")
	case service.ExecuteRetry:
		return verrors.NewFromEchoHTTPError(
			errors.New("email delivery is transiently failing; retry scheduled"),
			http.StatusServiceUnavailable)
	default:
		return c.JSON(http.StatusOK, map[string]string{"status": "done"})
	}
}
