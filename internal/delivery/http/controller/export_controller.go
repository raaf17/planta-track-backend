package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type ExportController struct {
	ExportUseCase usecase.ExportUseCase
	Log           *logrus.Logger
}

func NewExportController(uc usecase.ExportUseCase, log *logrus.Logger) *ExportController {
	return &ExportController{ExportUseCase: uc, Log: log}
}

func (c *ExportController) ExportAbsensi(ctx *fiber.Ctx) error {
	req := new(model.ExportAbsensiRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.ExportUseCase.ExportAbsensi(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusAccepted).JSON(model.WebResponse[*model.ExportJobResponse]{Data: resp})
}

func (c *ExportController) ExportAktivitas(ctx *fiber.Ctx) error {
	req := new(model.ExportAktivitasRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.ExportUseCase.ExportAktivitas(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusAccepted).JSON(model.WebResponse[*model.ExportJobResponse]{Data: resp})
}

func (c *ExportController) ExportPenggajian(ctx *fiber.Ctx) error {
	req := new(model.ExportPenggajianRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.ExportUseCase.ExportPenggajian(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusAccepted).JSON(model.WebResponse[*model.ExportJobResponse]{Data: resp})
}

func (c *ExportController) ExportRekapKehadiran(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	resp, err := c.ExportUseCase.ExportAbsensi(ctx.Context(), userID, &model.ExportAbsensiRequest{
		KebunID:     ctx.FormValue("kebun_id"),
		TanggalFrom: ctx.FormValue("tanggal_from"),
		TanggalTo:   ctx.FormValue("tanggal_to"),
		Format:      ctx.FormValue("format", "xlsx"),
	})
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusAccepted).JSON(model.WebResponse[*model.ExportJobResponse]{Data: resp})
}

func (c *ExportController) History(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	list, total, err := c.ExportUseCase.GetHistory(ctx.Context(), userID, page, limit)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.ExportJobResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *ExportController) Download(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	url, err := c.ExportUseCase.GetDownloadURL(ctx.Context(), ctx.Params("job_id"), userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Redirect(url, fiber.StatusTemporaryRedirect)
}
