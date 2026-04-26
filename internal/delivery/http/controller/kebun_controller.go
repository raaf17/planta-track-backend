package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type KebunController struct {
	KebunUseCase usecase.KebunUseCase
	Log          *logrus.Logger
}

func NewKebunController(uc usecase.KebunUseCase, log *logrus.Logger) *KebunController {
	return &KebunController{KebunUseCase: uc, Log: log}
}

func (c *KebunController) Create(ctx *fiber.Ctx) error {
	req := new(model.CreateKebunRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.KebunUseCase.Create(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.KebunResponse]{Data: resp})
}

func (c *KebunController) Update(ctx *fiber.Ctx) error {
	req := new(model.UpdateKebunRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.KebunUseCase.Update(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.KebunResponse]{Data: resp})
}

func (c *KebunController) Delete(ctx *fiber.Ctx) error {
	if err := c.KebunUseCase.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "kebun dihapus"})
}

func (c *KebunController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.KebunUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.KebunResponse]{Data: resp})
}

func (c *KebunController) FindAll(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	req := &model.KebunListRequest{Search: ctx.Query("search"), Page: page, Limit: limit}
	list, total, err := c.KebunUseCase.FindAll(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.KebunResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}
