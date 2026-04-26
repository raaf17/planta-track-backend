package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserUseCase interface {
	Create(ctx context.Context, req *model.CreateUserRequest) (*model.UserResponse, error)
	Update(ctx context.Context, id string, req *model.UpdateUserRequest) (*model.UserResponse, error)
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*model.UserResponse, error)
	FindAll(ctx context.Context, req *model.UserListRequest) ([]model.UserResponse, int64, error)
}

type userUseCaseImpl struct {
	UserRepository repository.UserRepository
	RoleRepository repository.RoleRepository
	Log            *logrus.Logger
	Validate       *validator.Validate
}

func NewUserUseCase(userRepo repository.UserRepository, log *logrus.Logger, validate *validator.Validate) UserUseCase {
	return &userUseCaseImpl{UserRepository: userRepo, Log: log, Validate: validate}
}

func (u *userUseCaseImpl) Create(ctx context.Context, req *model.CreateUserRequest) (*model.UserResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	if _, err := u.UserRepository.FindByUsername(ctx, req.Username); err == nil {
		return nil, fmt.Errorf("username sudah digunakan")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal memproses password")
	}

	user := &entity.User{
		ID:       uuid.NewString(),
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashed),
		IsActive: true,
	}

	if u.RoleRepository != nil && len(req.Roles) > 0 {
		roles, err := u.RoleRepository.FindByNames(ctx, req.Roles)
		if err == nil {
			user.Roles = roles
		}
	}

	if err := u.UserRepository.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("gagal membuat user")
	}
	return converter.UserToResponse(user, ""), nil
}

func (u *userUseCaseImpl) Update(ctx context.Context, id string, req *model.UpdateUserRequest) (*model.UserResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}
	user, err := u.UserRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user tidak ditemukan")
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if err := u.UserRepository.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("gagal update user")
	}
	return converter.UserToResponse(user, ""), nil
}

func (u *userUseCaseImpl) Delete(ctx context.Context, id string) error {
	if _, err := u.UserRepository.FindByID(ctx, id); err != nil {
		return fmt.Errorf("user tidak ditemukan")
	}
	return u.UserRepository.Delete(ctx, id)
}

func (u *userUseCaseImpl) FindByID(ctx context.Context, id string) (*model.UserResponse, error) {
	user, err := u.UserRepository.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user tidak ditemukan")
		}
		return nil, err
	}
	return converter.UserToResponse(user, ""), nil
}

func (u *userUseCaseImpl) FindAll(ctx context.Context, req *model.UserListRequest) ([]model.UserResponse, int64, error) {
	filter := entity.UserFilter{
		Search:   req.Search,
		RoleName: req.RoleName,
		IsActive: req.IsActive,
		Page:     req.Page,
		Limit:    req.Limit,
	}
	users, total, err := u.UserRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return converter.UsersToResponse(users, func(_ string) string { return "" }), total, nil
}
