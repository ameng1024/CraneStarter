package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
	"aurvis.cn/crane-starter/gin-template/pkg/mail"
)

func TestBindAccountEmailRequiresCodeForCurrentAccount(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.EmailVerifyCode{}))
	userRepo := repository.NewUserRepository(db)
	require.NoError(t, userRepo.Create(ctx, &model.User{ID: "a", Username: "user_a"}))
	require.NoError(t, userRepo.Create(ctx, &model.User{ID: "b", Username: "user_b"}))
	cfg := &config.Config{}
	cfg.Server.Mode = "debug"
	cfg.JWT.Secret = "test-secret"
	svc := NewAuthService(userRepo, nil, repository.NewEmailCodeRepository(db), nil, cfg, mail.New(config.MailConfig{}))

	ticket, err := svc.SendAccountEmailCode(ctx, "a", "USER@example.com", "127.0.0.1")
	require.NoError(t, err)
	require.Len(t, ticket.DebugCode, 6)
	require.ErrorIs(t, svc.BindAccountEmail(ctx, "b", "user@example.com", ticket.DebugCode), ErrCodeInvalid)
	require.NoError(t, svc.BindAccountEmail(ctx, "a", "user@example.com", ticket.DebugCode))
	require.ErrorIs(t, svc.BindAccountEmail(ctx, "a", "user@example.com", ticket.DebugCode), ErrAccountEmailAlreadyBound)
	user, err := userRepo.GetByID(ctx, "a")
	require.NoError(t, err)
	require.Equal(t, "user@example.com", user.Email)
}
