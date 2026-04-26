package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/raaf17/planta-track-backend/internal/entity"
	gStorage "github.com/raaf17/planta-track-backend/internal/gateway/storage"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type SettingUseCase interface {
	GetAll(ctx context.Context) ([]model.SettingResponse, error)
	GetByGroup(ctx context.Context, group string) ([]model.SettingResponse, error)
	Update(ctx context.Context, req *model.UpdateSettingRequest, updatedBy string) error
	GetValue(ctx context.Context, key string) (string, error)
}

type settingUseCaseImpl struct {
	SettingRepository repository.SettingRepository
	Storage           gStorage.FileStorage
	Log               *logrus.Logger
	Validate          *validator.Validate
}

func NewSettingUseCase(settingRepo repository.SettingRepository, storage gStorage.FileStorage, log *logrus.Logger, validate *validator.Validate) SettingUseCase {
	return &settingUseCaseImpl{SettingRepository: settingRepo, Storage: storage, Log: log, Validate: validate}
}

func (u *settingUseCaseImpl) GetAll(ctx context.Context) ([]model.SettingResponse, error) {
	list, err := u.SettingRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return settingsToResponse(list), nil
}

func (u *settingUseCaseImpl) GetByGroup(ctx context.Context, group string) ([]model.SettingResponse, error) {
	list, err := u.SettingRepository.FindByGroup(ctx, group)
	if err != nil {
		return nil, err
	}
	return settingsToResponse(list), nil
}

func (u *settingUseCaseImpl) Update(ctx context.Context, req *model.UpdateSettingRequest, updatedBy string) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	items := make([]entity.Setting, 0, len(req.Settings))
	for _, s := range req.Settings {
		items = append(items, entity.Setting{Key: s.Key, Value: s.Value, UpdatedBy: updatedBy})
	}
	if err := u.SettingRepository.BulkUpsert(ctx, items); err != nil {
		return fmt.Errorf("gagal menyimpan pengaturan")
	}
	return nil
}

func (u *settingUseCaseImpl) GetValue(ctx context.Context, key string) (string, error) {
	s, err := u.SettingRepository.FindByKey(ctx, key)
	if err != nil {
		return "", fmt.Errorf("setting '%s' tidak ditemukan", key)
	}
	return s.Value, nil
}

func settingsToResponse(list []entity.Setting) []model.SettingResponse {
	resp := make([]model.SettingResponse, 0, len(list))
	for _, s := range list {
		resp = append(resp, model.SettingResponse{
			Key:         s.Key,
			Value:       s.Value,
			Description: s.Description,
			GroupName:   s.GroupName,
			IsPublic:    s.IsPublic,
		})
	}
	return resp
}
