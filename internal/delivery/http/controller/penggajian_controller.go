package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type PenggajianController struct {
	PenggajianUseCase usecase.PenggajianUseCase
	Log               *logrus.Logger
}

func NewPenggajianController(uc usecase.PenggajianUseCase, log *logrus.Logger) *PenggajianController {
	return &PenggajianController{PenggajianUseCase: uc, Log: log}
}

func (c *PenggajianController) Preview(ctx *fiber.Ctx) error {
	req := new(model.GeneratePenggajianRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PenggajianUseCase.Preview(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[[]model.PenggajianResponse]{Data: resp})
}

func (c *PenggajianController) Generate(ctx *fiber.Ctx) error {
	req := new(model.GeneratePenggajianRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PenggajianUseCase.Generate(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[[]model.PenggajianResponse]{Data: resp})
}

func (c *PenggajianController) FindAll(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	bulan, _ := strconv.Atoi(ctx.Query("bulan"))
	tahun, _ := strconv.Atoi(ctx.Query("tahun"))
	filter := entity.PenggajianFilter{
		KebunID:      ctx.Query("kebun_id"),
		UserID:       ctx.Query("user_id"),
		PeriodeBulan: bulan,
		PeriodeTahun: tahun,
		Status:       entity.PenggajianStatus(ctx.Query("status")),
		Page:         page,
		Limit:        limit,
	}
	list, total, err := c.PenggajianUseCase.FindAll(ctx.Context(), filter)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.PenggajianResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *PenggajianController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.PenggajianUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PenggajianDetailResponse]{Data: resp})
}

func (c *PenggajianController) Approve(ctx *fiber.Ctx) error {
	approverID := middleware.GetUserID(ctx)
	resp, err := c.PenggajianUseCase.Approve(ctx.Context(), ctx.Params("id"), approverID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PenggajianResponse]{Data: resp})
}

func (c *PenggajianController) BulkApprove(ctx *fiber.Ctx) error {
	req := new(model.BulkApprovePenggajianRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	approverID := middleware.GetUserID(ctx)
	if err := c.PenggajianUseCase.BulkApprove(ctx.Context(), req, approverID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "penggajian disetujui"})
}

func (c *PenggajianController) MarkPaid(ctx *fiber.Ctx) error {
	resp, err := c.PenggajianUseCase.MarkPaid(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PenggajianResponse]{Data: resp})
}

func (c *PenggajianController) MySalary(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	bulan, _ := strconv.Atoi(ctx.Query("bulan"))
	tahun, _ := strconv.Atoi(ctx.Query("tahun"))
	if bulan == 0 || tahun == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: "bulan dan tahun wajib diisi"})
	}
	resp, err := c.PenggajianUseCase.GetMySalary(ctx.Context(), userID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PenggajianDetailResponse]{Data: resp})
}

func (c *PenggajianController) GetSlip(ctx *fiber.Ctx) error {
	url, err := c.PenggajianUseCase.GetSlipURL(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: fiber.Map{"url": url}})
}
