package repository

import (
	"context"

	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type RoleRepository interface {
	FindAll(ctx context.Context) ([]entity.Role, error)
	FindByID(ctx context.Context, id string) (*entity.Role, error)
	FindByName(ctx context.Context, name string) (*entity.Role, error)
	FindByNames(ctx context.Context, names []string) ([]entity.Role, error)
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id string) error
	AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error
}

type roleRepositoryImpl struct{ DB *gorm.DB }

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepositoryImpl{DB: db}
}

func (r *roleRepositoryImpl) FindAll(ctx context.Context) ([]entity.Role, error) {
	var roles []entity.Role
	err := withContext(r.DB, ctx).Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *roleRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Role, error) {
	role := new(entity.Role)
	err := withContext(r.DB, ctx).Preload("Permissions").Where("id = ?", id).First(role).Error
	return role, err
}

func (r *roleRepositoryImpl) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	role := new(entity.Role)
	err := withContext(r.DB, ctx).Where("name = ?", name).First(role).Error
	return role, err
}

func (r *roleRepositoryImpl) FindByNames(ctx context.Context, names []string) ([]entity.Role, error) {
	var roles []entity.Role
	err := withContext(r.DB, ctx).Where("name IN ?", names).Find(&roles).Error
	return roles, err
}

func (r *roleRepositoryImpl) Create(ctx context.Context, role *entity.Role) error {
	return withContext(r.DB, ctx).Create(role).Error
}

func (r *roleRepositoryImpl) Update(ctx context.Context, role *entity.Role) error {
	return withContext(r.DB, ctx).Save(role).Error
}

func (r *roleRepositoryImpl) Delete(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).Where("id = ?", id).Delete(&entity.Role{}).Error
}

func (r *roleRepositoryImpl) AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	return withContext(r.DB, ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM role_permissions WHERE role_id = ?", roleID).Error; err != nil {
			return err
		}
		for _, pid := range permissionIDs {
			if err := tx.Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)", roleID, pid).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
