package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type NotificationController struct {
	NotifUseCase  usecase.NotificationUseCase
	NotifProducer messaging.NotificationProducer
	Log           *logrus.Logger
}

func NewNotificationController(uc usecase.NotificationUseCase, log *logrus.Logger) *NotificationController {
	return &NotificationController{NotifUseCase: uc, Log: log}
}

func (c *NotificationController) FindAll(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "20"))

	var isRead *bool
	if v := ctx.Query("is_read"); v != "" {
		b := v == "true"
		isRead = &b
	}

	list, total, err := c.NotifUseCase.GetByUser(ctx.Context(), userID, isRead, page, limit)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponsePaged[[]model.NotificationResponse]{
		Data:   list,
		Paging: model.NewPaging(page, limit, total),
	})
}

func (c *NotificationController) MarkRead(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	if err := c.NotifUseCase.MarkRead(ctx.Context(), ctx.Params("id"), userID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "notifikasi ditandai dibaca"})
}

func (c *NotificationController) MarkAllRead(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	if err := c.NotifUseCase.MarkAllRead(ctx.Context(), userID); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "semua notifikasi ditandai dibaca"})
}

func (c *NotificationController) Delete(ctx *fiber.Ctx) error {
	userID := middleware.GetUserID(ctx)
	if err := c.NotifUseCase.Delete(ctx.Context(), ctx.Params("id"), userID); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "notifikasi dihapus"})
}

func (c *NotificationController) Broadcast(ctx *fiber.Ctx) error {
	req := new(model.BroadcastRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	if c.NotifProducer != nil {
		payload := messaging.NotificationPayload{
			Title: req.Title,
			Body:  req.Body,
			Type:  "broadcast",
		}
		go func() {
			if len(req.UserIDs) > 0 {
				_ = c.NotifProducer.SendToUsers(ctx.Context(), req.UserIDs, payload)
			}
			for _, role := range req.RoleNames {
				_ = c.NotifProducer.SendToRole(ctx.Context(), role, payload)
			}
		}()
	}
	return ctx.JSON(model.WebResponse[any]{Data: "broadcast terkirim"})
}
