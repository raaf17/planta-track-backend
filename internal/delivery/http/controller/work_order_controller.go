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

type WorkOrderController struct {
	WorkOrderUseCase usecase.WorkOrderUseCase
	Log              *logrus.Logger
}

func NewWorkOrderController(uc usecase.WorkOrderUseCase, log *logrus.Logger) *WorkOrderController {
	return &WorkOrderController{WorkOrderUseCase: uc, Log: log}
}

func (c *WorkOrderController) Create(ctx *fiber.Ctx) error {
	req := new(model.CreateWorkOrderRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	createdBy := middleware.GetUserID(ctx)
	resp, err := c.WorkOrderUseCase.Create(ctx.Context(), createdBy, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.WorkOrderResponse]{Data: resp})
}

func (c *WorkOrderController) FindAll(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	filter := entity.WorkOrderFilter{
		KebunID:   ctx.Query("kebun_id"),
		Status:    entity.WorkOrderStatus(ctx.Query("status")),
		Prioritas: entity.WorkOrderPriority(ctx.Query("prioritas")),
		Page:      page,
		Limit:     limit,
	}
	list, total, err := c.WorkOrderUseCase.FindAll(ctx.Context(), filter)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.WorkOrderResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *WorkOrderController) FindByID(ctx *fiber.Ctx) error {
	resp, err := c.WorkOrderUseCase.FindByID(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.WorkOrderResponse]{Data: resp})
}

func (c *WorkOrderController) Update(ctx *fiber.Ctx) error {
	req := new(model.CreateWorkOrderRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.WorkOrderUseCase.Update(ctx.Context(), ctx.Params("id"), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.WorkOrderResponse]{Data: resp})
}

func (c *WorkOrderController) Assign(ctx *fiber.Ctx) error {
	req := new(model.AssignWorkOrderRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	assignerID := middleware.GetUserID(ctx)
	if err := c.WorkOrderUseCase.Assign(ctx.Context(), ctx.Params("id"), assignerID, req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "pekerja berhasil ditugaskan"})
}

func (c *WorkOrderController) Unassign(ctx *fiber.Ctx) error {
	if err := c.WorkOrderUseCase.Unassign(ctx.Context(), ctx.Params("id"), ctx.Params("user_id")); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "pekerja dihapus dari work order"})
}

func (c *WorkOrderController) MyTasks(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))
	userID := middleware.GetUserID(ctx)
	filter := entity.WorkOrderFilter{
		Status: entity.WorkOrderStatus(ctx.Query("status")),
		Page:   page, Limit: limit,
	}
	list, total, err := c.WorkOrderUseCase.GetMyTasks(ctx.Context(), userID, filter)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.WorkOrderResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *WorkOrderController) UpdateProgress(ctx *fiber.Ctx) error {
	req := new(model.WorkOrderProgressRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	if err := c.WorkOrderUseCase.UpdateProgress(ctx.Context(), ctx.Params("id"), userID, req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "progress diperbarui"})
}

func (c *WorkOrderController) Complete(ctx *fiber.Ctx) error {
	resp, err := c.WorkOrderUseCase.Complete(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.WorkOrderResponse]{Data: resp})
}

func (c *WorkOrderController) Cancel(ctx *fiber.Ctx) error {
	resp, err := c.WorkOrderUseCase.Cancel(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.WorkOrderResponse]{Data: resp})
}
