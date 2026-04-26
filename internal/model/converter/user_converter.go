package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func UserToResponse(u *entity.User, avatarURL string) *model.UserResponse {
	if u == nil {
		return nil
	}
	resp := &model.UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Username:  u.Username,
		Email:     u.Email,
		Phone:     u.Phone,
		AvatarURL: avatarURL,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
	for _, r := range u.Roles {
		resp.Roles = append(resp.Roles, model.RoleResponse{ID: r.ID, Name: r.Name})
	}
	return resp
}

func UsersToResponse(users []entity.User, avatarFn func(string) string) []model.UserResponse {
	res := make([]model.UserResponse, 0, len(users))
	for i := range users {
		r := UserToResponse(&users[i], avatarFn(users[i].AvatarKey))
		res = append(res, *r)
	}
	return res
}
