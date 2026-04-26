package usecase

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type NotificationUseCase interface {
	GetByUser(ctx context.Context, userID string, isRead *bool, page, limit int) ([]model.NotificationResponse, int64, error)
	MarkRead(ctx context.Context, id, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, id, userID string) error
	ProcessJob(ctx context.Context, job *model.NotificationJob) error
}

type notificationUseCaseImpl struct {
	NotifRepository repository.NotificationRepository
	Log             *logrus.Logger
}

func NewNotificationUseCase(notifRepo repository.NotificationRepository, log *logrus.Logger) NotificationUseCase {
	return &notificationUseCaseImpl{NotifRepository: notifRepo, Log: log}
}

func (u *notificationUseCaseImpl) GetByUser(ctx context.Context, userID string, isRead *bool, page, limit int) ([]model.NotificationResponse, int64, error) {
	filter := entity.NotificationFilter{UserID: userID, IsRead: isRead, Page: page, Limit: limit}
	list, total, err := u.NotifRepository.FindByUserID(ctx, userID, filter)
	if err != nil {
		return nil, 0, err
	}
	return converter.NotificationsToResponse(list), total, nil
}

func (u *notificationUseCaseImpl) MarkRead(ctx context.Context, id, userID string) error {
	return u.NotifRepository.MarkRead(ctx, id, userID)
}

func (u *notificationUseCaseImpl) MarkAllRead(ctx context.Context, userID string) error {
	return u.NotifRepository.MarkAllRead(ctx, userID)
}

func (u *notificationUseCaseImpl) Delete(ctx context.Context, id, userID string) error {
	return u.NotifRepository.Delete(ctx, id, userID)
}

func (u *notificationUseCaseImpl) ProcessJob(ctx context.Context, job *model.NotificationJob) error {
	u.Log.Debugf("processing notification job type=%s users=%v", job.Type, job.UserIDs)
	return nil
}
