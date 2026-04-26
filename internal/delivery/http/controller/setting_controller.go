package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type SettingController struct {
	SettingUseCase usecase.SettingUseCase
	Log            *logrus.Logger
}

func NewSettingController(uc usecase.SettingUseCase, log *logrus.Logger) *SettingController {
	return &SettingController{SettingUseCase: uc, Log: log}
}

func (c *SettingController) GetAll(ctx *fiber.Ctx) error {
	group := ctx.Query("group")
	var (
		resp []model.SettingResponse
		err  error
	)
	if group != "" {
		resp, err = c.SettingUseCase.GetByGroup(ctx.Context(), group)
	} else {
		resp, err = c.SettingUseCase.GetAll(ctx.Context())
	}
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[[]model.SettingResponse]{Data: resp})
}

func (c *SettingController) Update(ctx *fiber.Ctx) error {
	req := new(model.UpdateSettingRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	updatedBy := middleware.GetUserID(ctx)
	if err := c.SettingUseCase.Update(ctx.Context(), req, updatedBy); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "pengaturan diperbarui"})
}
