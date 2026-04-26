package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/raaf17/planta-track-backend/internal/gateway/messaging"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/raaf17/planta-track-backend/internal/model/converter"
	"github.com/raaf17/planta-track-backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthUseCase interface {
	Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error)
	Refresh(ctx context.Context, req *model.RefreshTokenRequest) (*model.LoginResponse, error)
	Logout(ctx context.Context, userID, sessionID string) error
	LogoutAll(ctx context.Context, userID string) error
	Me(ctx context.Context, userID string) (*model.UserResponse, error)
	ChangePassword(ctx context.Context, userID string, req *model.ChangePasswordRequest) error
	GetSessions(ctx context.Context, userID string) ([]model.SessionResponse, error)
	RevokeSession(ctx context.Context, userID, sessionID string) error
	RegisterFCMToken(ctx context.Context, userID string, req *model.FCMTokenRequest) error
	ValidateAccessToken(ctx context.Context, token string) (userID, sessionID string, err error)
}

type authUseCaseImpl struct {
	UserRepository    repository.UserRepository
	SessionRepository repository.SessionRepository
	NotifProducer     messaging.NotificationProducer
	Log               *logrus.Logger
	Validate          *validator.Validate
	JWTSecret         string
	JWTIssuer         string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
}

func NewAuthUseCase(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	notifProducer messaging.NotificationProducer,
	log *logrus.Logger,
	validate *validator.Validate,
) AuthUseCase {
	return &authUseCaseImpl{
		UserRepository:    userRepo,
		SessionRepository: sessionRepo,
		NotifProducer:     notifProducer,
		Log:               log,
		Validate:          validate,
		JWTSecret:         "change-this-in-production",
		JWTIssuer:         "kebun-api",
		AccessTokenTTL:    1 * time.Hour,
		RefreshTokenTTL:   7 * 24 * time.Hour,
	}
}

func (u *authUseCaseImpl) Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}

	attempts, err := u.UserRepository.CountLoginAttempts(ctx, req.Username, 15)
	if err == nil && attempts >= 5 {
		return nil, fmt.Errorf("akun terkunci sementara, terlalu banyak percobaan login")
	}

	user, err := u.UserRepository.FindByUsername(ctx, req.Username)
	if err != nil {
		_ = u.UserRepository.CreateLoginAttempt(ctx, req.Username, "", false)
		return nil, fmt.Errorf("username atau password salah")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("akun tidak aktif")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		_ = u.UserRepository.CreateLoginAttempt(ctx, req.Username, "", false)
		return nil, fmt.Errorf("username atau password salah")
	}

	_ = u.UserRepository.CreateLoginAttempt(ctx, req.Username, "", true)

	expiresAt := time.Now().Add(u.AccessTokenTTL)
	sessionID := uuid.NewString()
	accessToken, err := u.generateJWT(user.ID, sessionID, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token")
	}

	refreshToken := uuid.NewString() + "-" + uuid.NewString()
	refreshExp := time.Now().Add(u.RefreshTokenTTL)

	session := repository.BuildSession(
		sessionID, user.ID, refreshToken,
		req.DeviceName, req.DeviceOS, req.FCMToken,
		refreshExp,
	)
	if err := u.SessionRepository.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("gagal menyimpan session")
	}

	if err := u.SessionRepository.SetAccessToken(ctx, user.ID, sessionID, accessToken, u.AccessTokenTTL); err != nil {
		u.Log.WithError(err).Warn("failed to cache access token in redis")
	}

	resp := converter.UserToResponse(user, "")
	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		User:         *resp,
	}, nil
}

func (u *authUseCaseImpl) Refresh(ctx context.Context, req *model.RefreshTokenRequest) (*model.LoginResponse, error) {
	if err := u.Validate.Struct(req); err != nil {
		return nil, err
	}

	session, err := u.SessionRepository.FindByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token tidak valid atau sudah kadaluarsa")
	}

	user, err := u.UserRepository.FindByID(ctx, session.UserID)
	if err != nil || !user.IsActive {
		return nil, fmt.Errorf("user tidak ditemukan atau tidak aktif")
	}

	_ = u.SessionRepository.DeleteAccessToken(ctx, session.ID)

	expiresAt := time.Now().Add(u.AccessTokenTTL)
	accessToken, err := u.generateJWT(user.ID, session.ID, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token baru")
	}

	_ = u.SessionRepository.SetAccessToken(ctx, user.ID, session.ID, accessToken, u.AccessTokenTTL)

	resp := converter.UserToResponse(user, "")
	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
		ExpiresAt:    expiresAt,
		User:         *resp,
	}, nil
}

func (u *authUseCaseImpl) Logout(ctx context.Context, userID, sessionID string) error {
	_ = u.SessionRepository.DeleteAccessToken(ctx, sessionID)
	return u.SessionRepository.Revoke(ctx, sessionID)
}

func (u *authUseCaseImpl) LogoutAll(ctx context.Context, userID string) error {
	return u.SessionRepository.RevokeAllByUserID(ctx, userID)
}

func (u *authUseCaseImpl) Me(ctx context.Context, userID string) (*model.UserResponse, error) {
	user, err := u.UserRepository.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user tidak ditemukan")
		}
		return nil, err
	}
	return converter.UserToResponse(user, ""), nil
}

func (u *authUseCaseImpl) ChangePassword(ctx context.Context, userID string, req *model.ChangePasswordRequest) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	user, err := u.UserRepository.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user tidak ditemukan")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return fmt.Errorf("password lama tidak sesuai")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("gagal memproses password")
	}
	user.Password = string(hashed)
	return u.UserRepository.Update(ctx, user)
}

func (u *authUseCaseImpl) GetSessions(ctx context.Context, userID string) ([]model.SessionResponse, error) {
	sessions, err := u.SessionRepository.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var resp []model.SessionResponse
	for _, s := range sessions {
		resp = append(resp, model.SessionResponse{
			ID:         s.ID,
			DeviceName: s.DeviceName,
			DeviceOS:   s.DeviceOS,
			IPAddress:  s.IPAddress,
			CreatedAt:  s.CreatedAt,
			ExpiresAt:  s.ExpiresAt,
		})
	}
	return resp, nil
}

func (u *authUseCaseImpl) RevokeSession(ctx context.Context, userID, sessionID string) error {
	session, err := u.SessionRepository.FindByID(ctx, sessionID)
	if err != nil || session.UserID != userID {
		return fmt.Errorf("session tidak ditemukan")
	}
	_ = u.SessionRepository.DeleteAccessToken(ctx, sessionID)
	return u.SessionRepository.Revoke(ctx, sessionID)
}

func (u *authUseCaseImpl) RegisterFCMToken(ctx context.Context, userID string, req *model.FCMTokenRequest) error {
	if err := u.Validate.Struct(req); err != nil {
		return err
	}
	sessions, err := u.SessionRepository.FindByUserID(ctx, userID)
	if err != nil || len(sessions) == 0 {
		return nil
	}
	return u.SessionRepository.UpdateFCMToken(ctx, sessions[0].ID, req.FCMToken)
}

func (u *authUseCaseImpl) ValidateAccessToken(ctx context.Context, token string) (string, string, error) {
	userID, sessionID, err := u.SessionRepository.GetAccessToken(ctx, token)
	if err == nil && userID != "" {
		return userID, sessionID, nil
	}
	claims, err := u.parseJWT(token)
	if err != nil {
		return "", "", fmt.Errorf("token tidak valid")
	}
	return claims.UserID, claims.SessionID, nil
}

type kebunClaims struct {
	UserID    string `json:"uid"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func (u *authUseCaseImpl) generateJWT(userID, sessionID string, exp time.Time) (string, error) {
	claims := kebunClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    u.JWTIssuer,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.NewString(),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(u.JWTSecret))
}

func (u *authUseCaseImpl) parseJWT(tokenStr string) (*kebunClaims, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &kebunClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(u.JWTSecret), nil
	})
	if err != nil || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	claims, ok := t.Claims.(*kebunClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}
	return claims, nil
}
