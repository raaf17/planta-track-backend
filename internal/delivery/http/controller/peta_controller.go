package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type PetaController struct {
	PetaUseCase usecase.PetaUseCase
	Log         *logrus.Logger
}

func NewPetaController(uc usecase.PetaUseCase, log *logrus.Logger) *PetaController {
	return &PetaController{PetaUseCase: uc, Log: log}
}

func (c *PetaController) CreateKebun(ctx *fiber.Ctx) error {
	req := new(model.CreatePetaKebunRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PetaUseCase.CreateKebun(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.PetaKebunResponse]{Data: resp})
}

func (c *PetaController) GetKebun(ctx *fiber.Ctx) error {
	resp, err := c.PetaUseCase.GetKebunByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PetaKebunResponse]{Data: resp})
}

func (c *PetaController) UpdateKebun(ctx *fiber.Ctx) error {
	req := new(model.CreatePetaKebunRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PetaUseCase.UpdateKebun(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PetaKebunResponse]{Data: resp})
}

func (c *PetaController) DeleteKebun(ctx *fiber.Ctx) error {
	if err := c.PetaUseCase.DeleteKebun(ctx.Context(), ctx.Params("id")); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "peta kebun dihapus"})
}

func (c *PetaController) CreateBlok(ctx *fiber.Ctx) error {
	req := new(model.CreatePetaBlokRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PetaUseCase.CreateBlok(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.PetaBlokResponse]{Data: resp})
}

func (c *PetaController) UpdateBlok(ctx *fiber.Ctx) error {
	req := new(model.CreatePetaBlokRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.PetaUseCase.UpdateBlok(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PetaBlokResponse]{Data: resp})
}

func (c *PetaController) GetFull(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	resp, err := c.PetaUseCase.GetFull(ctx.Context(), kebunID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.PetaFullResponse]{Data: resp})
}

func (c *PetaController) GetHeatmap(ctx *fiber.Ctx) error {
	return ctx.JSON(model.WebResponse[any]{Data: fiber.Map{"points": []interface{}{}}})
}
