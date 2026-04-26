package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type KebunUseCase interface {
	Create(ctx context.Context, req *model.CreateKebunRequest) (*model.KebunResponse, error)
	Update(ctx context.Context, id string, req *model.UpdateKebunRequest) (*model.KebunResponse, error)
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*model.KebunResponse, error)
	FindAll(ctx context.Context, req *model.KebunListRequest) ([]model.KebunResponse, int64, error)
}

type kebunUseCaseImpl struct {
	KebunRepository repository.KebunRepository
	Log             *logrus.Logger
	Validate        *validator.Validate
}

func NewKebunUseCase(kebunRepo repository.KebunRepository, log *logrus.Logger, validate *validator.Validate) KebunUseCase {
	return &kebunUseCaseImpl{KebunRepository: kebunRepo, Log: log, Validate: validate}
}

func (u *kebunUseCaseImpl) Create(ctx context.Context, req *model.CreateKebunRequest) (*model.KebunResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	if _, err := u.KebunRepository.FindByKode(ctx, req.Kode); err == nil {
		return nil, fmt.Errorf("kode kebun sudah digunakan")
	}
	k := &entity.Kebun{
		ID:        uuid.NewString(),
		Kode:      req.Kode,
		Nama:      req.Nama,
		Alamat:    req.Alamat,
		LuasHa:    req.LuasHa,
		Provinsi:  req.Provinsi,
		Kabupaten: req.Kabupaten,
		Kecamatan: req.Kecamatan,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IsActive:  true,
	}
	if err := u.KebunRepository.Create(ctx, k); err != nil {
		return nil, fmt.Errorf("gagal membuat kebun")
	}
	return converter.KebunToResponse(k), nil
}

func (u *kebunUseCaseImpl) Update(ctx context.Context, id string, req *model.UpdateKebunRequest) (*model.KebunResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	k, err := u.KebunRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("kebun tidak ditemukan")
	}
	if req.Nama != "" {
		k.Nama = req.Nama
	}
	if req.Alamat != "" {
		k.Alamat = req.Alamat
	}
	if req.LuasHa > 0 {
		k.LuasHa = req.LuasHa
	}
	if req.Provinsi != "" {
		k.Provinsi = req.Provinsi
	}
	if req.Kabupaten != "" {
		k.Kabupaten = req.Kabupaten
	}
	if req.Kecamatan != "" {
		k.Kecamatan = req.Kecamatan
	}
	if req.Latitude != 0 {
		k.Latitude = req.Latitude
	}
	if req.Longitude != 0 {
		k.Longitude = req.Longitude
	}
	if req.IsActive != nil {
		k.IsActive = *req.IsActive
	}
	if err := u.KebunRepository.Update(ctx, k); err != nil {
		return nil, fmt.Errorf("gagal update kebun")
	}
	return converter.KebunToResponse(k), nil
}

func (u *kebunUseCaseImpl) Delete(ctx context.Context, id string) error {
	if _, err := u.KebunRepository.FindByID(ctx, id); err != nil {
		return fmt.Errorf("kebun tidak ditemukan")
	}
	return u.KebunRepository.Delete(ctx, id)
}

func (u *kebunUseCaseImpl) FindByID(ctx context.Context, id string) (*model.KebunResponse, error) {
	k, err := u.KebunRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("kebun tidak ditemukan")
	}
	return converter.KebunToResponse(k), nil
}

func (u *kebunUseCaseImpl) FindAll(ctx context.Context, req *model.KebunListRequest) ([]model.KebunResponse, int64, error) {
	filter := entity.KebunFilter{
		Search:   req.Search,
		IsActive: req.IsActive,
		Page:     req.Page,
		Limit:    req.Limit,
	}
	list, total, err := u.KebunRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return converter.KebunListToResponse(list), total, nil
}
