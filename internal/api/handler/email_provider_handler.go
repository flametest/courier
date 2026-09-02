package handler

import (
	"encoding/json"
	"net/http"

	"github.com/flametest/courier/internal/api/handler/converter"
	"github.com/flametest/courier/internal/api/middleware"
	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"github.com/labstack/echo/v4"
)

type EmailProviderHandler struct {
	providerService service.EmailProviderService
	sendService     service.EmailSendService
}

func NewEmailProviderHandler(providerService service.EmailProviderService, sendService service.EmailSendService) *EmailProviderHandler {
	return &EmailProviderHandler{providerService: providerService, sendService: sendService}
}

// bindBody binds the {"body": {...}} envelope into the full request struct
// and validates it (validator dives into the Body field), mirroring taskd.
// When the redaction Pre middleware stashed the original body (provider
// create/edit requests carry write-only secrets), it binds from that stash
// instead of the redacted copy the access-log layer saw.
func bindBody(c echo.Context, req any) error {
	var bindErr error
	if raw, ok := c.Get(middleware.RawBodyKey).([]byte); ok {
		bindErr = json.Unmarshal(raw, req)
	} else {
		bindErr = (&echo.DefaultBinder{}).BindBody(c, req)
	}
	if bindErr != nil {
		return verrors.BadRequestError(bindErr.Error())
	}
	if err := dto.Validate(req); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	return nil
}

func (h *EmailProviderHandler) Create(c echo.Context) error {
	req := &dto.CreateEmailProviderReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	provider, err := h.providerService.CreateProvider(c.Request().Context(), &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, converter.ToProviderDTO(provider))
}

func (h *EmailProviderHandler) List(c echo.Context) error {
	req := &dto.ListEmailProvidersReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	records, total, err := h.providerService.ListProviders(
		c.Request().Context(), converter.ProviderFilter(&req.Body), req.Body.Page, req.Body.PageSize)
	if err != nil {
		return err
	}
	page, pageSize := normalizePage(req.Body.Page, req.Body.PageSize)
	return c.JSON(http.StatusOK, dto.ListEmailProvidersResp{
		Records:  converter.ToProviderDTOs(records),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *EmailProviderHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	provider, err := h.providerService.GetProvider(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToProviderDTO(provider))
}

func (h *EmailProviderHandler) Edit(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	req := &dto.EditEmailProviderReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	provider, err := h.providerService.EditProvider(c.Request().Context(), id, &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToProviderDTO(provider))
}

// Test sends a fixed connectivity-test email through the provider.
func (h *EmailProviderHandler) Test(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	req := &dto.TestEmailProviderReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	resp, err := h.sendService.TestProvider(c.Request().Context(), id, req.Body.ToEmail)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *EmailProviderHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	if err := h.providerService.DeleteProvider(c.Request().Context(), id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return page, pageSize
}
