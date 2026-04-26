package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type SyncController struct {
	SyncUseCase usecase.SyncUseCase
	Log         *logrus.Logger
}

func NewSyncController(uc usecase.SyncUseCase, log *logrus.Logger) *SyncController {
	return &SyncController{SyncUseCase: uc, Log: log}
}

func (c *SyncController) Push(ctx *fiber.Ctx) error {
	req := new(model.SyncPushRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	resp, err := c.SyncUseCase.Push(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.SyncPushResponse]{Data: resp})
}

func (c *SyncController) Pull(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	req := &model.SyncPullRequest{
		LastSyncAt: ctx.Query("last_sync_at"),
		KebunID:    ctx.Query("kebun_id"),
	}
	resp, err := c.SyncUseCase.Pull(ctx.Context(), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.SyncPullResponse]{Data: resp})
}

func (c *SyncController) Status(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	resp, err := c.SyncUseCase.GetStatus(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.SyncStatusResponse]{Data: resp})
}
