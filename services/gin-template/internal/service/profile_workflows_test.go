package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestAccountProfileAndNotificationPreferences(t *testing.T) {
	db := testdb.Open(t, &model.User{}, &model.UserBinding{}, &model.UserNotificationSetting{})
	s := NewAccountService(repository.NewUserRepository(db), repository.NewAccountRepository(db), nil, nil)
	ctx := t.Context()
	user := model.User{ID: "u", Username: "reader", Email: "reader@example.test", Signature: "原签名"}
	require.NoError(t, db.Create(&user).Error)
	require.NoError(t, db.Create(&model.UserBinding{ID: "binding", UserID: user.ID, Provider: model.BindingProviderPhone, Account: "13800000000", BoundAt: time.Now()}).Error)
	first, err := s.Overview(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, "reader", first.Profile.Nickname)
	require.Equal(t, "13800000000", first.Profile.Phone)
	require.True(t, first.Security.PhoneBound)
	require.Len(t, first.Notifications, 3)
	for _, opt := range first.Notifications {
		require.True(t, opt.Enabled)
	}
	_, err = s.UpdateProfile(ctx, user.ID, &dto.UpdateProfileRequest{Nickname: field(" ")})
	require.ErrorIs(t, err, ErrEmptyNickname)
	_, err = s.UpdateProfile(ctx, user.ID, &dto.UpdateProfileRequest{Email: field("new@example.test")})
	require.ErrorIs(t, err, ErrEmailVerificationRequired)
	tags := []dto.ProfileTag{{Label: " 设计 "}, {Label: " "}, {Label: "阅读"}}
	profile, err := s.UpdateProfile(ctx, user.ID, &dto.UpdateProfileRequest{
		Nickname: field(" 读者 "), Signature: field(""), Team: field("内容组"), City: field("上海"), Tags: &tags,
	})
	require.NoError(t, err)
	require.Equal(t, "读者", profile.Nickname)
	require.Equal(t, []dto.ProfileTag{{Key: "tag-0", Label: "设计"}, {Key: "tag-1", Label: "阅读"}}, profile.Tags)
	_, err = s.SaveAvatar(ctx, user.ID, "/uploads/avatar.png")
	require.NoError(t, err)
	update := func(items ...dto.NotificationItem) error {
		_, err := s.UpdateNotifications(ctx, user.ID, &dto.UpdateNotificationRequest{Items: items})
		return err
	}
	require.NoError(t, update(dto.NotificationItem{Key: "user-message", Enabled: false}, dto.NotificationItem{Key: "todo-task", Enabled: false}))
	require.NoError(t, update(dto.NotificationItem{Key: "todo-task", Enabled: true}))
	// A later invalid entry must not commit the valid prefix.
	for _, key := range []string{"unknown", "user-message"} {
		require.Error(t, update(dto.NotificationItem{Key: "user-message", Enabled: true}, dto.NotificationItem{Key: key, Enabled: true}))
	}
	after, err := s.Overview(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, "内容组", after.Profile.Team)
	require.Equal(t, "上海", after.Profile.City)
	require.Empty(t, after.Profile.Signature)
	require.Equal(t, user.Email, after.Profile.Email)
	require.Equal(t, "/uploads/avatar.png", after.Profile.Avatar)
	prefs := map[string]bool{}
	for _, opt := range after.Notifications {
		prefs[opt.Key] = opt.Enabled
	}
	require.Equal(t, map[string]bool{"user-message": false, "system-message": true, "todo-task": true}, prefs)
	_, err = s.Overview(ctx, "missing")
	require.ErrorIs(t, err, ErrUserNotFound)
	_, err = s.SaveAvatar(ctx, "missing", "dummy")
	require.ErrorIs(t, err, ErrUserNotFound)
	_, err = s.UpdateProfile(ctx, "missing", &dto.UpdateProfileRequest{})
	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestMediaLibraryFiltersAndGlobalTotals(t *testing.T) {
	db := testdb.Open(t, &model.MediaAsset{})
	s := NewMediaService(repository.NewMediaRepository(db))
	ctx := t.Context()
	for _, asset := range []dto.MediaAssetResponse{
		{ID: "cover", Name: "Cover", URL: "/cover", Kind: model.MediaKindImage, Scope: "article", Size: 120},
		{Name: "头像", URL: "/avatar", Kind: model.MediaKindImage, Scope: "avatar", Size: 30},
		{Name: "文档", URL: "/file", Kind: model.MediaKindFile, Scope: "article", Size: 200},
	} {
		require.NoError(t, s.Record(ctx, &asset))
	}
	page, err := s.List(ctx, &dto.ListMediaRequest{Kind: model.MediaKindImage, Scope: "article"})
	require.NoError(t, err)
	require.Equal(t, 24, page.PageSize)
	require.Len(t, page.List, 1)
	require.Equal(t, "cover", page.List[0].ID)
	require.EqualValues(t, 1, page.Total)
	require.EqualValues(t, 3, page.Stats.Total)
	require.EqualValues(t, 350, page.Stats.TotalSize)
	require.EqualValues(t, 2, page.Stats.ByKind[model.MediaKindImage])
	require.NoError(t, s.Delete(ctx, "cover"))
	require.ErrorIs(t, s.Delete(ctx, "cover"), ErrMediaNotFound)
	remaining, err := s.List(ctx, &dto.ListMediaRequest{PageSize: 1, Page: 2})
	require.NoError(t, err)
	require.Len(t, remaining.List, 1)
	require.EqualValues(t, 2, remaining.Total)
	require.EqualValues(t, 230, remaining.Stats.TotalSize)
}

func TestOperationLogTimeWindowAndBusinessResult(t *testing.T) {
	db := testdb.Open(t, &model.AuditLog{})
	svc := NewAuditService(repository.NewAuditRepository(db))
	ctx := t.Context()
	at := time.Date(2026, 12, 10, 23, 59, 59, 0, time.Local)
	for _, entry := range []model.AuditLog{
		{Module: "content", Action: model.AuditActionUpdate, ActorName: "alice", StatusCode: 200, CreatedAt: at},
		{Module: "content", Action: model.AuditActionUpdate, ActorName: "bob", StatusCode: 400, CreatedAt: at.Add(time.Second)},
		{Module: "messages", Action: model.AuditActionCreate, ActorName: "bob", StatusCode: 200, CreatedAt: at},
	} {
		require.NoError(t, svc.Record(ctx, &entry))
	}
	page, err := svc.List(ctx, &dto.ListAuditLogsRequest{Module: "content", Action: model.AuditActionUpdate, Start: "2026-12-10", End: "2026-12-10"})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.List, 1)
	require.True(t, page.List[0].Success)
	require.Equal(t, "alice", page.List[0].ActorName)
	require.ElementsMatch(t, []string{"content", "messages"}, page.Modules)
	later, err := svc.List(ctx, &dto.ListAuditLogsRequest{Start: at.Add(time.Second).Format(time.RFC3339)})
	require.NoError(t, err)
	require.Len(t, later.List, 1)
	require.False(t, later.List[0].Success)
	require.Equal(t, "bob", later.List[0].ActorName)
}
