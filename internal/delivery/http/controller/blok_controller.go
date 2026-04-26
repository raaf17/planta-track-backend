package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type BlokController struct {
	BlokUseCase usecase.BlokUseCase
	Log         *logrus.Logger
}

func NewBlokController(uc usecase.BlokUseCase, log *logrus.Logger) *BlokController {
	return &BlokController{BlokUseCase: uc, Log: log}
}

func (c *BlokController) Create(ctx *fiber.Ctx) error {
	req := new(model.CreateBlokRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.BlokUseCase.Create(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.BlokResponse]{Data: resp})
}

func (c *BlokController) Update(ctx *fiber.Ctx) error {
	req := new(model.UpdateBlokRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.BlokUseCase.Update(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.BlokResponse]{Data: resp})
}

func (c *BlokController) Delete(ctx *fiber.Ctx) error {
	if err := c.BlokUseCase.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "blok dihapus"})
}

func (c *BlokController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.BlokUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.BlokResponse]{Data: resp})
}

func (c *BlokController) FindByKebun(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	list, total, err := c.BlokUseCase.FindByKebun(ctx.Context(), ctx.Params("kebun_id"), page, limit)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.BlokResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}
