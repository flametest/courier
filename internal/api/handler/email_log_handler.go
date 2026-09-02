package handler

import (
	"net/http"

	"github.com/flametest/courier/internal/api/handler/converter"
	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"github.com/labstack/echo/v4"
)

type EmailLogHandler struct {
	logService service.EmailLogService
}

func NewEmailLogHandler(logService service.EmailLogService) *EmailLogHandler {
	return &EmailLogHandler{logService: logService}
}

// List returns send logs (without rendered content, which keeps responses lean).
func (h *EmailLogHandler) List(c echo.Context) error {
	req := &dto.ListEmailLogsReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	records, total, err := h.logService.ListLogs(
		c.Request().Context(), converter.LogFilter(&req.Body), req.Body.Page, req.Body.PageSize)
	if err != nil {
		return err
	}
	page, pageSize := dto.NormalizePage(req.Body.Page, req.Body.PageSize)
	return c.JSON(http.StatusOK, dto.ListEmailLogsResp{
		Records:  converter.ToLogDTOs(records),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// Get returns one log including the rendered content (may be empty for
// terminal rows, which clear their content).
func (h *EmailLogHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	log, err := h.logService.GetLog(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToLogDetailDTO(log))
}
