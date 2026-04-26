package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type PetaRepository interface {
	FindKebunByKebunID(ctx context.Context, kebunID string) (*entity.PetaKebun, error)
	FindAllKebun(ctx context.Context) ([]entity.PetaKebun, error)
	CreateKebun(ctx context.Context, p *entity.PetaKebun) error
	UpdateKebun(ctx context.Context, p *entity.PetaKebun) error
	DeleteKebun(ctx context.Context, kebunID string) error

	FindBlokByBlokID(ctx context.Context, blokID string) (*entity.PetaBlok, error)
	FindBlokByKebunID(ctx context.Context, kebunID string) ([]entity.PetaBlok, error)
	CreateBlok(ctx context.Context, p *entity.PetaBlok) error
	UpdateBlok(ctx context.Context, p *entity.PetaBlok) error
	DeleteBlok(ctx context.Context, blokID string) error

	IsPointInKebun(ctx context.Context, kebunID string, lat, lng float64) (bool, float64, error)
}

type petaRepositoryImpl struct{ DB *gorm.DB }

func NewPetaRepository(db *gorm.DB) PetaRepository {
	return &petaRepositoryImpl{DB: db}
}

func (r *petaRepositoryImpl) FindKebunByKebunID(ctx context.Context, kebunID string) (*entity.PetaKebun, error) {
	p := new(entity.PetaKebun)
	err := withContext(r.DB, ctx).
		Preload("Kebun").
		Where("kebun_id = ?", kebunID).First(p).Error
	return p, err
}

func (r *petaRepositoryImpl) FindAllKebun(ctx context.Context) ([]entity.PetaKebun, error) {
	var list []entity.PetaKebun
	err := withContext(r.DB, ctx).Preload("Kebun").Find(&list).Error
	return list, err
}

func (r *petaRepositoryImpl) CreateKebun(ctx context.Context, p *entity.PetaKebun) error {
	return withContext(r.DB, ctx).Exec(`
		INSERT INTO peta_kebun (id, kebun_id, geometry, luas_calc_ha, center_lat, center_lng, zoom_level, geojson, created_at, updated_at)
		VALUES (
			gen_random_uuid(), ?, ST_SetSRID(ST_GeomFromGeoJSON(?), 4326),
			ST_Area(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326)::geography) / 10000,
			ST_Y(ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326))),
			ST_X(ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326))),
			?, ?::jsonb, NOW(), NOW()
		)`,
		p.KebunID, p.GeoJSON, p.GeoJSON, p.GeoJSON, p.GeoJSON,
		p.ZoomLevel, p.GeoJSON,
	).Error
}

func (r *petaRepositoryImpl) UpdateKebun(ctx context.Context, p *entity.PetaKebun) error {
	return withContext(r.DB, ctx).Exec(`
		UPDATE peta_kebun SET
			geometry     = ST_SetSRID(ST_GeomFromGeoJSON(?), 4326),
			luas_calc_ha = ST_Area(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326)::geography) / 10000,
			center_lat   = ST_Y(ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326))),
			center_lng   = ST_X(ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326))),
			zoom_level   = ?,
			geojson      = ?::jsonb,
			updated_at   = NOW()
		WHERE kebun_id = ?`,
		p.GeoJSON, p.GeoJSON, p.GeoJSON, p.GeoJSON,
		p.ZoomLevel, p.GeoJSON, p.KebunID,
	).Error
}

func (r *petaRepositoryImpl) DeleteKebun(ctx context.Context, kebunID string) error {
	return withContext(r.DB, ctx).
		Where("kebun_id = ?", kebunID).Delete(&entity.PetaKebun{}).Error
}

func (r *petaRepositoryImpl) FindBlokByBlokID(ctx context.Context, blokID string) (*entity.PetaBlok, error) {
	p := new(entity.PetaBlok)
	err := withContext(r.DB, ctx).
		Preload("Blok").Preload("Kebun").
		Where("blok_id = ?", blokID).First(p).Error
	return p, err
}

func (r *petaRepositoryImpl) FindBlokByKebunID(ctx context.Context, kebunID string) ([]entity.PetaBlok, error) {
	var list []entity.PetaBlok
	err := withContext(r.DB, ctx).
		Preload("Blok").
		Where("kebun_id = ?", kebunID).Find(&list).Error
	return list, err
}

func (r *petaRepositoryImpl) CreateBlok(ctx context.Context, p *entity.PetaBlok) error {
	return withContext(r.DB, ctx).Exec(`
		INSERT INTO peta_blok (id, blok_id, kebun_id, geometry, luas_calc_ha, geojson, created_at, updated_at)
		VALUES (
			gen_random_uuid(), ?, ?,
			ST_SetSRID(ST_GeomFromGeoJSON(?), 4326),
			ST_Area(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326)::geography) / 10000,
			?::jsonb, NOW(), NOW()
		)`,
		p.BlokID, p.KebunID, p.GeoJSON, p.GeoJSON, p.GeoJSON,
	).Error
}

func (r *petaRepositoryImpl) UpdateBlok(ctx context.Context, p *entity.PetaBlok) error {
	return withContext(r.DB, ctx).Exec(`
		UPDATE peta_blok SET
			geometry     = ST_SetSRID(ST_GeomFromGeoJSON(?), 4326),
			luas_calc_ha = ST_Area(ST_SetSRID(ST_GeomFromGeoJSON(?), 4326)::geography) / 10000,
			geojson      = ?::jsonb,
			updated_at   = NOW()
		WHERE blok_id = ?`,
		p.GeoJSON, p.GeoJSON, p.GeoJSON, p.BlokID,
	).Error
}

func (r *petaRepositoryImpl) DeleteBlok(ctx context.Context, blokID string) error {
	return withContext(r.DB, ctx).
		Where("blok_id = ?", blokID).Delete(&entity.PetaBlok{}).Error
}

func (r *petaRepositoryImpl) IsPointInKebun(ctx context.Context, kebunID string, lat, lng float64) (bool, float64, error) {
	type result struct {
		IsInside bool
		Distance float64
	}
	var res result
	err := withContext(r.DB, ctx).Raw(`
		SELECT
			ST_Contains(geometry, ST_SetSRID(ST_Point(?, ?), 4326)) AS is_inside,
			ST_Distance(
				geometry::geography,
				ST_SetSRID(ST_Point(?, ?), 4326)::geography
			) AS distance
		FROM peta_kebun
		WHERE kebun_id = ?
		LIMIT 1
	`, lng, lat, lng, lat, kebunID).Scan(&res).Error
	return res.IsInside, res.Distance, err
}
