package repository

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestDeleteRollbackAndReregistration(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.UserBinding{}, &model.UserNotificationSetting{})
	require.NoError(t, db.Exec("CREATE UNIQUE INDEX qa_phone ON users(phone) WHERE phone <> ''").Error)
	ctx := t.Context()
	accounts, users := NewAccountRepository(db), NewUserRepository(db)
	u := model.User{ID: "old", Username: "reader", Email: "reader@example.test", Phone: "13800000001"}
	require.NoError(t, db.Create(&u).Error)
	require.NoError(t, accounts.SaveNotifications(ctx, []model.UserNotificationSetting{{UserID: u.ID, Key: "user-message", Enabled: false}}))
	settings, err := accounts.ListNotifications(ctx, u.ID)
	require.NoError(t, err)
	require.Len(t, settings, 1)
	require.False(t, settings[0].Enabled)
	require.NoError(t, db.Migrator().DropTable(&model.UserBinding{}))
	require.Error(t, users.Delete(ctx, u.ID))
	var current model.User
	require.NoError(t, db.First(&current).Error)
	require.Equal(t, u.Username, current.Username)
	require.Equal(t, u.Phone, current.Phone)
	require.NoError(t, db.AutoMigrate(&model.UserBinding{}))
	require.NoError(t, db.Create(&model.UserBinding{ID: "binding", UserID: u.ID, Provider: model.BindingProviderPhone, Account: u.Phone}).Error)
	require.NoError(t, users.Delete(ctx, u.ID))
	var count int64
	require.NoError(t, db.Model(&model.UserBinding{}).Count(&count).Error)
	require.Zero(t, count)
	u.ID = "new"
	require.NoError(t, db.Create(&u).Error)
	stale := u
	stalePassword := "old-" + "password"
	stale.Password = stalePassword
	require.Error(t, accounts.DeleteAccount(ctx, &stale))
	require.NoError(t, accounts.DeleteAccount(ctx, &u))
}

func TestFeedbackOnlyFirstHandlerWins(t *testing.T) {
	db := testdb.Open(t, &model.Feedback{})
	if db.Dialector.Name() == "postgres" {
		pool, err := db.DB()
		require.NoError(t, err)
		pool.SetMaxOpenConns(2)
	}
	repo := NewFeedbackRepository(db)
	require.NoError(t, db.Create(&model.Feedback{ID: "case", Status: model.FeedbackStatusPending}).Error)
	results := make(chan error, 2)
	for _, name := range []string{"first", "second"} {
		go func() {
			results <- repo.Update(t.Context(), &model.Feedback{ID: "case", Status: model.FeedbackStatusDone, AdminNote: name, HandledBy: name}, nil)
		}()
	}
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	require.NoError(t, b)
	require.True(t, errors.Is(a, ErrFeedbackClosed), "%v", a)
	var saved model.Feedback
	require.NoError(t, db.First(&saved).Error)
	require.NotEmpty(t, saved.AdminNote)
	require.Equal(t, saved.AdminNote, saved.HandledBy)
}
