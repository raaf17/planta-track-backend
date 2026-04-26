package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type PetaUseCase interface {
	CreateKebun(ctx context.Context, req *model.CreatePetaKebunRequest) (*model.PetaKebunResponse, error)
	UpdateKebun(ctx context.Context, kebunID string, req *model.CreatePetaKebunRequest) (*model.PetaKebunResponse, error)
	DeleteKebun(ctx context.Context, kebunID string) error
	GetKebunByID(ctx context.Context, kebunID string) (*model.PetaKebunResponse, error)
	CreateBlok(ctx context.Context, req *model.CreatePetaBlokRequest) (*model.PetaBlokResponse, error)
	UpdateBlok(ctx context.Context, blokID string, req *model.CreatePetaBlokRequest) (*model.PetaBlokResponse, error)
	GetFull(ctx context.Context, kebunID string) (*model.PetaFullResponse, error)
}

type petaUseCaseImpl struct {
	PetaRepository repository.PetaRepository
	Log            *logrus.Logger
	Validate       *validator.Validate
}

func NewPetaUseCase(petaRepo repository.PetaRepository, log *logrus.Logger, validate *validator.Validate) PetaUseCase {
	return &petaUseCaseImpl{PetaRepository: petaRepo, Log: log, Validate: validate}
}

func (u *petaUseCaseImpl) CreateKebun(ctx context.Context, req *model.CreatePetaKebunRequest) (*model.PetaKebunResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	geoStr, err := marshalGeoJSON(req.GeoJSON)
	if err != nil {
		return nil, fmt.Errorf("format geojson tidak valid")
	}
	p := &entity.PetaKebun{
		KebunID:   req.KebunID,
		GeoJSON:   geoStr,
		ZoomLevel: req.ZoomLevel,
	}
	if p.ZoomLevel == 0 {
		p.ZoomLevel = 14
	}
	if err := u.PetaRepository.CreateKebun(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal menyimpan peta kebun")
	}
	return petaKebunToResponse(p, req.GeoJSON), nil
}

func (u *petaUseCaseImpl) UpdateKebun(ctx context.Context, kebunID string, req *model.CreatePetaKebunRequest) (*model.PetaKebunResponse, error) {
	geoStr, err := marshalGeoJSON(req.GeoJSON)
	if err != nil {
		return nil, fmt.Errorf("format geojson tidak valid")
	}
	p := &entity.PetaKebun{
		KebunID:   kebunID,
		GeoJSON:   geoStr,
		ZoomLevel: req.ZoomLevel,
	}
	if err := u.PetaRepository.UpdateKebun(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal update peta kebun")
	}
	return petaKebunToResponse(p, req.GeoJSON), nil
}

func (u *petaUseCaseImpl) DeleteKebun(ctx context.Context, kebunID string) error {
	return u.PetaRepository.DeleteKebun(ctx, kebunID)
}

func (u *petaUseCaseImpl) GetKebunByID(ctx context.Context, kebunID string) (*model.PetaKebunResponse, error) {
	p, err := u.PetaRepository.FindKebunByKebunID(ctx, kebunID)
	if err != nil {
		return nil, fmt.Errorf("peta kebun tidak ditemukan")
	}
	var gj interface{}
	_ = json.Unmarshal([]byte(p.GeoJSON), &gj)
	return petaKebunToResponse(p, gj), nil
}

func (u *petaUseCaseImpl) CreateBlok(ctx context.Context, req *model.CreatePetaBlokRequest) (*model.PetaBlokResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	geoStr, err := marshalGeoJSON(req.GeoJSON)
	if err != nil {
		return nil, fmt.Errorf("format geojson tidak valid")
	}
	p := &entity.PetaBlok{BlokID: req.BlokID, GeoJSON: geoStr}
	if err := u.PetaRepository.CreateBlok(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal menyimpan peta blok")
	}
	return petaBlokToResponse(p, req.GeoJSON), nil
}

func (u *petaUseCaseImpl) UpdateBlok(ctx context.Context, blokID string, req *model.CreatePetaBlokRequest) (*model.PetaBlokResponse, error) {
	geoStr, err := marshalGeoJSON(req.GeoJSON)
	if err != nil {
		return nil, fmt.Errorf("format geojson tidak valid")
	}
	p := &entity.PetaBlok{BlokID: blokID, GeoJSON: geoStr}
	if err := u.PetaRepository.UpdateBlok(ctx, p); err != nil {
		return nil, fmt.Errorf("gagal update peta blok")
	}
	return petaBlokToResponse(p, req.GeoJSON), nil
}

func (u *petaUseCaseImpl) GetFull(ctx context.Context, kebunID string) (*model.PetaFullResponse, error) {
	kebunList, err := u.PetaRepository.FindAllKebun(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data peta")
	}
	blokList, _ := u.PetaRepository.FindBlokByKebunID(ctx, kebunID)

	resp := &model.PetaFullResponse{}
	for i := range kebunList {
		var gj interface{}
		_ = json.Unmarshal([]byte(kebunList[i].GeoJSON), &gj)
		resp.Kebun = append(resp.Kebun, *petaKebunToResponse(&kebunList[i], gj))
	}
	for i := range blokList {
		var gj interface{}
		_ = json.Unmarshal([]byte(blokList[i].GeoJSON), &gj)
		resp.Blok = append(resp.Blok, *petaBlokToResponse(&blokList[i], gj))
	}
	return resp, nil
}

func marshalGeoJSON(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func petaKebunToResponse(p *entity.PetaKebun, gj interface{}) *model.PetaKebunResponse {
	r := &model.PetaKebunResponse{
		ID:         p.ID,
		KebunID:    p.KebunID,
		LuasCalcHa: p.LuasCalcHa,
		CenterLat:  p.CenterLat,
		CenterLng:  p.CenterLng,
		ZoomLevel:  p.ZoomLevel,
		GeoJSON:    gj,
	}
	if p.Kebun != nil {
		r.KebunNama = p.Kebun.Nama
	}
	return r
}

func petaBlokToResponse(p *entity.PetaBlok, gj interface{}) *model.PetaBlokResponse {
	r := &model.PetaBlokResponse{
		ID:         p.ID,
		BlokID:     p.BlokID,
		KebunID:    p.KebunID,
		LuasCalcHa: p.LuasCalcHa,
		GeoJSON:    gj,
	}
	if p.Blok != nil {
		r.BlokNama = p.Blok.Nama
	}
	return r
}
