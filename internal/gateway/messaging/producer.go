package messaging

import "context"

type NotificationProducer interface {
	SendToUser(ctx context.Context, userID string, payload NotificationPayload) error
	SendToUsers(ctx context.Context, userIDs []string, payload NotificationPayload) error
	SendToRole(ctx context.Context, role string, payload NotificationPayload) error
}

type NotificationPayload struct {
	Title         string
	Body          string
	Type          string
	ReferenceID   string
	ReferenceType string
	Data          map[string]string
}
