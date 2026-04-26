package messaging

import (
	"context"
	"encoding/json"
	"time"

	firebase "firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type fcmNotificationProducer struct {
	FCMClient         *firebase.Client
	SessionRepository repository.SessionRepository
	NotifRepository   repository.NotificationRepository
	Log               *logrus.Logger
}

func NewNotificationProducer(
	fcmClient *firebase.Client,
	sessionRepo repository.SessionRepository,
	notifRepo repository.NotificationRepository,
	log *logrus.Logger,
) NotificationProducer {
	return &fcmNotificationProducer{
		FCMClient:         fcmClient,
		SessionRepository: sessionRepo,
		NotifRepository:   notifRepo,
		Log:               log,
	}
}

func (p *fcmNotificationProducer) SendToUser(ctx context.Context, userID string, payload NotificationPayload) error {
	n := entity.Notification{
		ID:            uuid.NewString(),
		UserID:        userID,
		Title:         payload.Title,
		Body:          payload.Body,
		Type:          entity.NotificationType(payload.Type),
		ReferenceID:   payload.ReferenceID,
		ReferenceType: payload.ReferenceType,
		CreatedAt:     time.Now(),
	}
	if payload.Data != nil {
		if b, err := json.Marshal(payload.Data); err == nil {
			n.Data = string(b)
		}
	}
	if err := p.NotifRepository.Create(ctx, &n); err != nil {
		p.Log.WithError(err).Error("failed to save notification to db")
	}

	tokens, err := p.SessionRepository.FindActiveFCMTokens(ctx, []string{userID})
	if err != nil || len(tokens) == 0 {
		return nil
	}
	return p.sendFCM(ctx, tokens, payload)
}

func (p *fcmNotificationProducer) SendToUsers(ctx context.Context, userIDs []string, payload NotificationPayload) error {
	ns := make([]entity.Notification, 0, len(userIDs))
	for _, uid := range userIDs {
		ns = append(ns, entity.Notification{
			ID:            uuid.NewString(),
			UserID:        uid,
			Title:         payload.Title,
			Body:          payload.Body,
			Type:          entity.NotificationType(payload.Type),
			ReferenceID:   payload.ReferenceID,
			ReferenceType: payload.ReferenceType,
			CreatedAt:     time.Now(),
		})
	}
	if err := p.NotifRepository.CreateBulk(ctx, ns); err != nil {
		p.Log.WithError(err).Error("failed to bulk save notifications")
	}

	tokens, err := p.SessionRepository.FindActiveFCMTokens(ctx, userIDs)
	if err != nil || len(tokens) == 0 {
		return nil
	}
	return p.sendFCM(ctx, tokens, payload)
}

func (p *fcmNotificationProducer) SendToRole(ctx context.Context, role string, payload NotificationPayload) error {
	msg := &firebase.Message{
		Topic: "role_" + role,
		Notification: &firebase.Notification{
			Title: payload.Title,
			Body:  payload.Body,
		},
		Data: payload.Data,
	}
	if _, err := p.FCMClient.Send(ctx, msg); err != nil {
		p.Log.WithError(err).Errorf("failed to send FCM to role %s", role)
		return err
	}
	return nil
}

func (p *fcmNotificationProducer) sendFCM(ctx context.Context, tokens []string, payload NotificationPayload) error {
	if len(tokens) == 0 {
		return nil
	}
	const batchSize = 500
	for i := 0; i < len(tokens); i += batchSize {
		end := i + batchSize
		if end > len(tokens) {
			end = len(tokens)
		}
		msg := &firebase.MulticastMessage{
			Tokens: tokens[i:end],
			Notification: &firebase.Notification{
				Title: payload.Title,
				Body:  payload.Body,
			},
			Data: payload.Data,
			Android: &firebase.AndroidConfig{
				Priority: "high",
			},
		}
		resp, err := p.FCMClient.SendEachForMulticast(ctx, msg)
		if err != nil {
			p.Log.WithError(err).Error("FCM multicast error")
			return err
		}
		p.Log.Debugf("FCM sent: success=%d failure=%d", resp.SuccessCount, resp.FailureCount)
	}
	return nil
}
