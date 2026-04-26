package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type BlokUseCase interface {
	Create(ctx context.Context, req *model.CreateBlokRequest) (*model.BlokResponse, error)
	Update(ctx context.Context, id string, req *model.UpdateBlokRequest) (*model.BlokResponse, error)
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*model.BlokResponse, error)
	FindByKebun(ctx context.Context, kebunID string, page, limit int) ([]model.BlokResponse, int64, error)
}

type blokUseCaseImpl struct {
	BlokRepository repository.BlokRepository
	Log            *logrus.Logger
	Validate       *validator.Validate
}

func NewBlokUseCase(blokRepo repository.BlokRepository, log *logrus.Logger, validate *validator.Validate) BlokUseCase {
	return &blokUseCaseImpl{BlokRepository: blokRepo, Log: log, Validate: validate}
}

func (u *blokUseCaseImpl) Create(ctx context.Context, req *model.CreateBlokRequest) (*model.BlokResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	b := &entity.Blok{
		ID:             uuid.NewString(),
		KebunID:        req.KebunID,
		JenisTanamanID: req.JenisTanamanID,
		Kode:           req.Kode,
		Nama:           req.Nama,
		LuasHa:         req.LuasHa,
		TahunTanam:     req.TahunTanam,
		JumlahPohon:    req.JumlahPohon,
		IsActive:       true,
	}
	if err := u.BlokRepository.Create(ctx, b); err != nil {
		return nil, fmt.Errorf("gagal membuat blok")
	}
	return blokToResponse(b), nil
}

func (u *blokUseCaseImpl) Update(ctx context.Context, id string, req *model.UpdateBlokRequest) (*model.BlokResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	b, err := u.BlokRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("blok tidak ditemukan")
	}
	if req.Nama != "" {
		b.Nama = req.Nama
	}
	if req.LuasHa > 0 {
		b.LuasHa = req.LuasHa
	}
	if req.JenisTanamanID != "" {
		b.JenisTanamanID = req.JenisTanamanID
	}
	if req.TahunTanam > 0 {
		b.TahunTanam = req.TahunTanam
	}
	if req.JumlahPohon > 0 {
		b.JumlahPohon = req.JumlahPohon
	}
	if req.IsActive != nil {
		b.IsActive = *req.IsActive
	}
	if err := u.BlokRepository.Update(ctx, b); err != nil {
		return nil, fmt.Errorf("gagal update blok")
	}
	return blokToResponse(b), nil
}

func (u *blokUseCaseImpl) Delete(ctx context.Context, id string) error {
	if _, err := u.BlokRepository.FindByID(ctx, id); err != nil {
		return fmt.Errorf("blok tidak ditemukan")
	}
	return u.BlokRepository.Delete(ctx, id)
}

func (u *blokUseCaseImpl) FindByID(ctx context.Context, id string) (*model.BlokResponse, error) {
	b, err := u.BlokRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("blok tidak ditemukan")
	}
	return blokToResponse(b), nil
}

func (u *blokUseCaseImpl) FindByKebun(ctx context.Context, kebunID string, page, limit int) ([]model.BlokResponse, int64, error) {
	list, total, err := u.BlokRepository.FindByKebunID(ctx, kebunID, entity.BlokFilter{
		KebunID: kebunID,
		Page:    page,
		Limit:   limit,
	})
	if err != nil {
		return nil, 0, err
	}
	var resp []model.BlokResponse
	for i := range list {
		resp = append(resp, *blokToResponse(&list[i]))
	}
	return resp, total, nil
}

func blokToResponse(b *entity.Blok) *model.BlokResponse {
	r := &model.BlokResponse{
		ID:             b.ID,
		KebunID:        b.KebunID,
		JenisTanamanID: b.JenisTanamanID,
		Kode:           b.Kode,
		Nama:           b.Nama,
		LuasHa:         b.LuasHa,
		TahunTanam:     b.TahunTanam,
		JumlahPohon:    b.JumlahPohon,
		IsActive:       b.IsActive,
		CreatedAt:      b.CreatedAt,
	}
	if b.Kebun != nil {
		r.KebunNama = b.Kebun.Nama
	}
	return r
}
