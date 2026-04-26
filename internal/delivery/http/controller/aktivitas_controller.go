package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type AktivitasController struct {
	AktivitasUseCase usecase.AktivitasUseCase
	Log              *logrus.Logger
}

func NewAktivitasController(uc usecase.AktivitasUseCase, log *logrus.Logger) *AktivitasController {
	return &AktivitasController{AktivitasUseCase: uc, Log: log}
}

func (c *AktivitasController) Create(ctx *fiber.Ctx) error {
	req := new(model.CreateAktivitasRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.AktivitasUseCase.Create(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.AktivitasResponse]{Data: resp})
}

func (c *AktivitasController) FindAll(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	req := &model.AktivitasFilter{
		UserID:           ctx.Query("user_id"),
		KebunID:          ctx.Query("kebun_id"),
		JenisAktivitasID: ctx.Query("jenis_aktivitas_id"),
		Status:           ctx.Query("status"),
		TanggalFrom:      ctx.Query("tanggal_from"),
		TanggalTo:        ctx.Query("tanggal_to"),
		Page:             page,
		Limit:            limit,
	}
	list, total, err := c.AktivitasUseCase.FindAll(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.AktivitasResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *AktivitasController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.AktivitasUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AktivitasResponse]{Data: resp})
}

func (c *AktivitasController) Update(ctx *fiber.Ctx) error {
	req := new(model.UpdateAktivitasRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.AktivitasUseCase.Update(ctx.Context(), ctx.Params("id"), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AktivitasResponse]{Data: resp})
}

func (c *AktivitasController) Delete(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	if err := c.AktivitasUseCase.Delete(ctx.Context(), ctx.Params("id"), userID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "aktivitas dihapus"})
}

func (c *AktivitasController) Approve(ctx *fiber.Ctx) error {
	approverID := middleware.GetUserID(ctx)
	resp, err := c.AktivitasUseCase.Approve(ctx.Context(), ctx.Params("id"), approverID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AktivitasResponse]{Data: resp})
}

func (c *AktivitasController) Reject(ctx *fiber.Ctx) error {
	req := new(model.AktivitasApprovalRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	approverID := middleware.GetUserID(ctx)
	resp, err := c.AktivitasUseCase.Reject(ctx.Context(), ctx.Params("id"), approverID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AktivitasResponse]{Data: resp})
}

func (c *AktivitasController) BulkSync(ctx *fiber.Ctx) error {
	req := new(model.BulkSyncAktivitasRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	processed, errs, _ := c.AktivitasUseCase.BulkSync(ctx.Context(), userID, req)
	return ctx.JSON(model.WebResponse[any]{Data: fiber.Map{
		"processed": processed,
		"errors":    errs,
	}})
}
