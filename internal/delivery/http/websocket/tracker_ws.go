package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/raaf17/planta-track-backend/internal/gateway/realtime"
	"github.com/raaf17/planta-track-backend/internal/usecase"
	"github.com/sirupsen/logrus"
)

type TrackerWS struct {
	Hub         realtime.TrackerHub
	AuthUseCase usecase.AuthUseCase
	Log         *logrus.Logger
}

func NewTrackerWS(hub realtime.TrackerHub, authUC usecase.AuthUseCase, log *logrus.Logger) *TrackerWS {
	return &TrackerWS{Hub: hub, AuthUseCase: authUC, Log: log}
}

func (ws *TrackerWS) Upgrade(ctx *fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(ctx) {
		return ctx.Next()
	}
	return fiber.ErrUpgradeRequired
}

func (ws *TrackerWS) Handle(c *websocket.Conn) {
	token := c.Query("token")
	if token == "" {
		token = strings.TrimPrefix(c.Headers("Authorization"), "Bearer ")
	}

	userID, _, err := ws.AuthUseCase.ValidateAccessToken(context.Background(), token)
	if err != nil || userID == "" {
		ws.Log.Warn("ws: unauthorized connection attempt")
		_ = c.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "unauthorized"),
		)
		return
	}

	client := realtime.NewWSClient(userID)
	ws.Hub.Register(client)
	ws.Log.Infof("ws: client connected userID=%s", userID)

	defer func() {
		ws.Hub.Unregister(client)
		ws.Log.Infof("ws: client disconnected userID=%s", userID)
	}()

	go func() {
		for {
			select {
			case msg, ok := <-client.Send:
				if !ok {
					return
				}
				data, err := json.Marshal(msg)
				if err != nil {
					continue
				}
				if err := c.WriteMessage(websocket.TextMessage, data); err != nil {
					ws.Log.WithError(err).Warnf("ws: write error userID=%s", userID)
					return
				}
			case <-client.Done:
				return
			}
		}
	}()

	c.SetPongHandler(func(string) error {
		return c.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		if err := c.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			break
		}
		mt, _, err := c.ReadMessage()
		if err != nil {
			break
		}
		if mt == websocket.PingMessage {
			if err := c.WriteMessage(websocket.PongMessage, nil); err != nil {
				break
			}
		}
	}

	close(client.Done)
}
