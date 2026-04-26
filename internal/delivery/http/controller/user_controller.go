package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type UserController struct {
	UserUseCase usecase.UserUseCase
	Log         *logrus.Logger
}

func NewUserController(uc usecase.UserUseCase, log *logrus.Logger) *UserController {
	return &UserController{UserUseCase: uc, Log: log}
}

func (c *UserController) Create(ctx *fiber.Ctx) error {
	req := new(model.CreateUserRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.UserUseCase.Create(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.UserResponse]{Data: resp})
}

func (c *UserController) Update(ctx *fiber.Ctx) error {
	req := new(model.UpdateUserRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.UserUseCase.Update(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.UserResponse]{Data: resp})
}

func (c *UserController) Delete(ctx *fiber.Ctx) error {
	if err := c.UserUseCase.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "user dihapus"})
}

func (c *UserController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.UserUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.UserResponse]{Data: resp})
}

func (c *UserController) FindAll(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	req := &model.UserListRequest{
		Search:   ctx.Query("search"),
		RoleName: ctx.Query("role"),
		Page:     page,
		Limit:    limit,
	}
	list, total, err := c.UserUseCase.FindAll(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.UserResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}
