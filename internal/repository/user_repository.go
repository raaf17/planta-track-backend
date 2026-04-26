package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*entity.User, error)
	FindByUsername(ctx context.Context, username string) (*entity.User, error)
	FindAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id string) error
	CountLoginAttempts(ctx context.Context, username string, windowMinute int) (int64, error)
	CreateLoginAttempt(ctx context.Context, username, ip string, success bool) error
}

type userRepositoryImpl struct{ DB *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{DB: db}
}

func (r *userRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.User, error) {
	u := new(entity.User)
	err := withContext(r.DB, ctx).
		Preload("Roles.Permissions").
		Where("id = ? AND deleted_at IS NULL", id).
		First(u).Error
	return u, err
}

func (r *userRepositoryImpl) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	u := new(entity.User)
	err := withContext(r.DB, ctx).
		Preload("Roles.Permissions").
		Where("username = ? AND deleted_at IS NULL", username).
		First(u).Error
	return u, err
}

func (r *userRepositoryImpl) FindAll(ctx context.Context, f entity.UserFilter) ([]entity.User, int64, error) {
	page, limit := normalizePage(f.Page, f.Limit)
	q := withContext(r.DB, ctx).
		Preload("Roles").
		Where("deleted_at IS NULL")

	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name ILIKE ? OR username ILIKE ? OR email ILIKE ?", like, like, like)
	}
	if f.RoleName != "" {
		q = q.Joins("JOIN user_roles ur ON ur.user_id = users.id").
			Joins("JOIN roles r ON r.id = ur.role_id").
			Where("r.name = ?", f.RoleName)
	}
	if f.IsActive != nil {
		q = q.Where("is_active = ?", *f.IsActive)
	}

	var total int64
	if err := q.Model(&entity.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []entity.User
	err := q.Offset(offset(page, limit)).Limit(limit).
		Order("created_at DESC").Find(&users).Error
	return users, total, err
}

func (r *userRepositoryImpl) Create(ctx context.Context, u *entity.User) error {
	return withContext(r.DB, ctx).Create(u).Error
}

func (r *userRepositoryImpl) Update(ctx context.Context, u *entity.User) error {
	return withContext(r.DB, ctx).Save(u).Error
}

func (r *userRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.User{}).
		Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *userRepositoryImpl) CountLoginAttempts(ctx context.Context, username string, windowMin int) (int64, error) {
	var count int64
	err := withContext(r.DB, ctx).
		Table("login_attempts").
		Where("username = ? AND is_success = FALSE AND attempted_at > NOW() - INTERVAL '1 minute' * ?", username, windowMin).
		Count(&count).Error
	return count, err
}

func (r *userRepositoryImpl) CreateLoginAttempt(ctx context.Context, username, ip string, success bool) error {
	return withContext(r.DB, ctx).
		Exec("INSERT INTO login_attempts (username, ip_address, is_success) VALUES (?, ?::inet, ?)", username, ip, success).Error
}
