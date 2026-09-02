package handler

import (
	"net/http"

	"github.com/flametest/courier/internal/api/handler/converter"
	"github.com/flametest/courier/internal/service"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"github.com/labstack/echo/v4"
)

type EmailTemplateHandler struct {
	templateService service.EmailTemplateService
}

func NewEmailTemplateHandler(templateService service.EmailTemplateService) *EmailTemplateHandler {
	return &EmailTemplateHandler{templateService: templateService}
}

func (h *EmailTemplateHandler) Create(c echo.Context) error {
	req := &dto.CreateEmailTemplateReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	tpl, err := h.templateService.CreateTemplate(c.Request().Context(), &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, converter.ToTemplateDTO(tpl))
}

func (h *EmailTemplateHandler) List(c echo.Context) error {
	req := &dto.ListEmailTemplatesReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	records, total, err := h.templateService.ListTemplates(
		c.Request().Context(), converter.TemplateFilter(&req.Body), req.Body.Page, req.Body.PageSize)
	if err != nil {
		return err
	}
	page, pageSize := dto.NormalizePage(req.Body.Page, req.Body.PageSize)
	return c.JSON(http.StatusOK, dto.ListEmailTemplatesResp{
		Records:  converter.ToTemplateDTOs(records),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *EmailTemplateHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	tpl, err := h.templateService.GetTemplate(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToTemplateDTO(tpl))
}

func (h *EmailTemplateHandler) Edit(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	req := &dto.EditEmailTemplateReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	tpl, err := h.templateService.EditTemplate(c.Request().Context(), id, &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToTemplateDTO(tpl))
}

func (h *EmailTemplateHandler) Activate(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	tpl, err := h.templateService.ActivateTemplate(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToTemplateDTO(tpl))
}

func (h *EmailTemplateHandler) Deactivate(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	tpl, err := h.templateService.DeactivateTemplate(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, converter.ToTemplateDTO(tpl))
}

func (h *EmailTemplateHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if err := dto.Validate(&dto.IDParam{ID: id}); err != nil {
		return verrors.BadRequestError(err.Error())
	}
	if err := h.templateService.DeleteTemplate(c.Request().Context(), id); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// Preview renders arbitrary template sources against sample params without
// touching the database.
func (h *EmailTemplateHandler) Preview(c echo.Context) error {
	req := &dto.PreviewEmailTemplateReq{}
	if err := bindBody(c, req); err != nil {
		return err
	}
	preview, err := h.templateService.PreviewTemplate(c.Request().Context(), &req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, preview)
}
