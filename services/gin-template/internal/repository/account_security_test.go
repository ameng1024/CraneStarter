package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

func TestBindAccountEmailConsumesCodeOnlyOnSuccess(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.EmailVerifyCode{}))
	user := model.User{ID: "user", Username: "user"}
	require.NoError(t, db.Create(&user).Error)

	repo := NewEmailCodeRepository(db)
	code := model.EmailVerifyCode{
		Email: "user@example.com", Scene: "bind-test", ExpiresAt: time.Now().Add(time.Minute),
	}
	require.NoError(t, repo.Create(ctx, &code))

	bound, err := repo.BindAccountEmail(ctx, code.ID, "missing", code.Email, 5)
	require.NoError(t, err)
	require.False(t, bound)
	bound, err = repo.BindAccountEmail(ctx, code.ID, user.ID, code.Email, 5)
	require.NoError(t, err)
	require.True(t, bound)
	bound, err = repo.BindAccountEmail(ctx, code.ID, user.ID, code.Email, 5)
	require.NoError(t, err)
	require.False(t, bound)

	updated, err := NewUserRepository(db).GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, code.Email, updated.Email)
}

func TestDeleteAccountClearsBindingsAndRejectsStalePassword(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.UserBinding{}))
	user := model.User{ID: "user", Username: "user", Password: "current-hash"}
	require.NoError(t, db.Create(&user).Error)
	binding := model.UserBinding{ID: "binding", UserID: user.ID, Provider: model.BindingProviderWeChat}
	require.NoError(t, db.Create(&binding).Error)
	repo := NewAccountRepository(db)
	stale := user
	// 模拟密码被改过：带着旧的密码哈希来注销，应当被拒绝
	staleHash := "hash-" + t.Name()
	stale.Password = staleHash
	require.ErrorIs(t, repo.DeleteAccount(ctx, &stale), gorm.ErrRecordNotFound)
	items, err := repo.ListBindings(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, items, 1)

	require.NoError(t, repo.DeleteAccount(ctx, &user))
	items, err = repo.ListBindings(ctx, user.ID)
	require.NoError(t, err)
	require.Empty(t, items)
	deleted, err := NewUserRepository(db).GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.Nil(t, deleted)
}
