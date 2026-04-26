package controller

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/delivery/http/middleware"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type TrackerController struct {
	TrackerUseCase usecase.TrackerUseCase
	Log            *logrus.Logger
}

func NewTrackerController(uc usecase.TrackerUseCase, log *logrus.Logger) *TrackerController {
	return &TrackerController{TrackerUseCase: uc, Log: log}
}

// @Summary Kirim lokasi GPS
// @Tags Tracker
// @Security BearerAuth
// @Router /api/v1/tracker/location [post]
func (c *TrackerController) SaveLocation(ctx *fiber.Ctx) error {
	req := new(model.LocationRequest)
	if err := ctx.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	userID := middleware.GetUserID(ctx)
	if err := c.TrackerUseCase.SaveLocation(ctx.Context(), userID, req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[any]{Data: "lokasi disimpan"})
}

// @Summary Live tracker semua pekerja
// @Tags Tracker
// @Security BearerAuth
// @Router /api/v1/tracker/live [get]
func (c *TrackerController) GetLive(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")
	resp, err := c.TrackerUseCase.GetLive(ctx.Context(), kebunID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[[]model.LiveTrackerResponse]{Data: resp})
}

// @Summary Riwayat GPS per user
// @Tags Tracker
// @Security BearerAuth
// @Router /api/v1/tracker/history/:user_id [get]
func (c *TrackerController) GetHistory(ctx *fiber.Ctx) error {
	userID := ctx.Params("user_id")
	date := ctx.Query("date")
	if date == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Errors: "parameter date wajib diisi (YYYY-MM-DD)",
		})
	}
	resp, err := c.TrackerUseCase.GetHistory(ctx.Context(), userID, date, 1, 500)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.TrackerHistoryResponse]{Data: resp})
}

// @Summary Cek geofence
// @Tags Tracker
// @Security BearerAuth
// @Router /api/v1/tracker/geofence/check [get]
func (c *TrackerController) CheckGeofence(ctx *fiber.Ctx) error {
	req := new(model.GeofenceCheckRequest)
	if err := ctx.QueryParser(req); err != nil {
		return fiber.ErrBadRequest
	}
	resp, err := c.TrackerUseCase.CheckGeofence(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{Errors: err.Error()})
	}
	return ctx.JSON(model.WebResponse[*model.GeofenceCheckResponse]{Data: resp})
}

// @Summary SSE live stream tracker
// @Tags Tracker
// @Security BearerAuth
// @Router /api/v1/tracker/live/stream [get]
func (c *TrackerController) LiveStream(ctx *fiber.Ctx) error {
	kebunID := ctx.Query("kebun_id")

	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache")
	ctx.Set("Connection", "keep-alive")
	ctx.Set("Transfer-Encoding", "chunked")
	ctx.Set("X-Accel-Buffering", "no")

	trackerUC := c.TrackerUseCase
	log := c.Log

	ctx.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		sendLive(w, trackerUC, kebunID, log)

		for {
			select {
			case <-ticker.C:
				if err := sendLive(w, trackerUC, kebunID, log); err != nil {
					return
				}
			}
		}
	})

	return nil
}

func sendLive(w *bufio.Writer, uc usecase.TrackerUseCase, kebunID string, log *logrus.Logger) error {
	data, err := uc.GetLive(context.Background(), kebunID)
	if err != nil {
		log.WithError(err).Warn("sse: failed to get live data")
		return nil
	}

	b, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
		return err
	}

	return w.Flush()
}
