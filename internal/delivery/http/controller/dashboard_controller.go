package controller

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type DashboardController struct {
	DashboardUseCase usecase.DashboardUseCase
	Log              *logrus.Logger
}

func NewDashboardController(uc usecase.DashboardUseCase, log *logrus.Logger) *DashboardController {
	return &DashboardController{DashboardUseCase: uc, Log: log}
}

func (c *DashboardController) Summary(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	resp, err := c.DashboardUseCase.GetSummary(ctx.Context(), kebunID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[map[string]interface{}]{Data: resp})
}

func (c *DashboardController) Produktivitas(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	bulan, _ := strconv.Atoi(ctx.Query("bulan", strconv.Itoa(int(time.Now().Month()))))
	tahun, _ := strconv.Atoi(ctx.Query("tahun", strconv.Itoa(time.Now().Year())))
	resp, err := c.DashboardUseCase.GetProduktivitas(ctx.Context(), kebunID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[map[string]interface{}]{Data: resp})
}

func (c *DashboardController) AbsensiRate(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	bulan, _ := strconv.Atoi(ctx.Query("bulan", strconv.Itoa(int(time.Now().Month()))))
	tahun, _ := strconv.Atoi(ctx.Query("tahun", strconv.Itoa(time.Now().Year())))
	resp, err := c.DashboardUseCase.GetAbsensiRate(ctx.Context(), kebunID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[map[string]interface{}]{Data: resp})
}

func (c *DashboardController) AktivitasChart(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	bulan, _ := strconv.Atoi(ctx.Query("bulan", strconv.Itoa(int(time.Now().Month()))))
	tahun, _ := strconv.Atoi(ctx.Query("tahun", strconv.Itoa(time.Now().Year())))
	resp, err := c.DashboardUseCase.GetAktivitasChart(ctx.Context(), kebunID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[map[string]interface{}]{Data: resp})
}

func (c *DashboardController) PenggajianSummary(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	bulan, _ := strconv.Atoi(ctx.Query("bulan", strconv.Itoa(int(time.Now().Month()))))
	tahun, _ := strconv.Atoi(ctx.Query("tahun", strconv.Itoa(time.Now().Year())))
	resp, err := c.DashboardUseCase.GetPenggajianSummary(ctx.Context(), kebunID, bulan, tahun)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[map[string]interface{}]{Data: resp})
}
