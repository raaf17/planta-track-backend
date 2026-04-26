package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type AbsensiController struct {
	AbsensiUseCase usecase.AbsensiUseCase
	Log            *logrus.Logger
}

func NewAbsensiController(uc usecase.AbsensiUseCase, log *logrus.Logger) *AbsensiController {
	return &AbsensiController{AbsensiUseCase: uc, Log: log}
}

// @Summary Check-in
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/check-in [post]
func (c *AbsensiController) CheckIn(ctx *fiber.Ctx) error {
	req := new(model.CheckInRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.AbsensiUseCase.CheckIn(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.AbsensiResponse]{Data: resp})
}

// @Summary Check-out
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/check-out [post]
func (c *AbsensiController) CheckOut(ctx *fiber.Ctx) error {
	req := new(model.CheckOutRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.AbsensiUseCase.CheckOut(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AbsensiResponse]{Data: resp})
}

// @Summary Absensi hari ini
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/today [get]
func (c *AbsensiController) Today(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	resp, err := c.AbsensiUseCase.GetToday(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AbsensiResponse]{Data: resp})
}

// @Summary Riwayat absensi
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/history [get]
func (c *AbsensiController) History(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	req := &model.AbsensiFilter{
		UserID:         ctx.Query("user_id"),
		KebunID:        ctx.Query("kebun_id"),
		Status:         ctx.Query("status"),
		ApprovalStatus: ctx.Query("approval_status"),
		TanggalFrom:    ctx.Query("tanggal_from"),
		TanggalTo:      ctx.Query("tanggal_to"),
		Page:           page,
		Limit:          limit,
	}
	// Pekerja hanya bisa lihat absensinya sendiri
	if req.UserID == "" {
		req.UserID = middleware.GetUserID(ctx)
	}
	list, total, err := c.AbsensiUseCase.GetHistory(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.AbsensiResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

// @Summary Approve absensi
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/:id/approve [put]
func (c *AbsensiController) Approve(ctx *fiber.Ctx) error {
	approverID := middleware.GetUserID(ctx)
	resp, err := c.AbsensiUseCase.Approve(ctx.Context(), ctx.Params("id"), approverID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AbsensiResponse]{Data: resp})
}

// @Summary Reject absensi
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/:id/reject [put]
func (c *AbsensiController) Reject(ctx *fiber.Ctx) error {
	req := new(model.AbsensiApprovalRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	approverID := middleware.GetUserID(ctx)
	resp, err := c.AbsensiUseCase.Reject(ctx.Context(), ctx.Params("id"), approverID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.AbsensiResponse]{Data: resp})
}

// @Summary Rekap bulanan
// @Tags Absensi
// @Security BearerAuth
// @Router /api/v1/absensi/rekap-bulanan [get]
func (c *AbsensiController) RekapBulanan(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	bulan, _ := strconv.Atoi(ctx.Query("bulan"))
	tahun, _ := strconv.Atoi(ctx.Query("tahun"))
	if bulan == 0 || tahun == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: "bulan dan tahun wajib diisi"})
	}
	resp, err := c.AbsensiUseCase.RekapBulanan(ctx.Context(), kebunID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[[]model.RekapBulananResponse]{Data: resp})
}

// @Summary Matrix absensi (alias rekap)
// @Tags Absensi
// @Router /api/v1/absensi/matrix [get]
func (c *AbsensiController) Matrix(ctx *fiber.Ctx) error {
	return c.RekapBulanan(ctx)
}
