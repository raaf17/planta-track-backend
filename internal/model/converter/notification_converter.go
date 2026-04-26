package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func NotificationToResponse(n *entity.Notification) *model.NotificationResponse {
	if n == nil {
		return nil
	}
	return &model.NotificationResponse{
		ID:            n.ID,
		Title:         n.Title,
		Body:          n.Body,
		Type:          string(n.Type),
		ReferenceID:   n.ReferenceID,
		ReferenceType: n.ReferenceType,
		IsRead:        n.IsRead,
		ReadAt:        n.ReadAt,
		CreatedAt:     n.CreatedAt,
	}
}

func NotificationsToResponse(list []entity.Notification) []model.NotificationResponse {
	res := make([]model.NotificationResponse, 0, len(list))
	for i := range list {
		res = append(res, *NotificationToResponse(&list[i]))
	}
	return res
}
