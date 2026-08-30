package handler

import (
	"errors"
	"net/http"

	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"github.com/labstack/echo/v4"
)

type EmailSendHandler struct {
	sendService service.EmailSendService
}

func NewEmailSendHandler(sendService service.EmailSendService) *EmailSendHandler {
	return &EmailSendHandler{sendService: sendService}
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
	body := &dto.ExecuteEmailBody{}
	if err := (&echo.DefaultBinder{}).BindBody(c, body); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	if err := dto.Validate(body); err != nil {
		return verrors.BadRequestError(err.Error())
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
