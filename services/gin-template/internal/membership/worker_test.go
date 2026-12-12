package membership

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

func TestLatePaymentAfterOrderTimeout(t *testing.T) {
	s, plan := qualityFixture(t)
	ctx := t.Context()
	now := time.Now()
	for _, tc := range []struct {
		no  string
		ttl time.Duration
	}{{"late", -time.Hour}, {"open", time.Hour}} {
		order := &model.MembershipOrder{OrderNo: tc.no, UserID: "member", Channel: model.ChannelWechat, Amount: plan.SalePrice,
			PlanKey: plan.PlanKey, PlanSnapshot: plan, Status: model.OrderStatusPending, ExpireAt: now.Add(tc.ttl)}
		require.NoError(t, s.db.Create(order).Error)
	}
	check := func(no, status string) {
		t.Helper()
		var row model.MembershipOrder
		require.NoError(t, s.db.Where("order_no = ?", no).First(&row).Error)
		require.Equal(t, status, row.Status)
	}
	s.expirePendingOrders(ctx)
	check("open", model.OrderStatusPending)
	check("late", model.OrderStatusExpired)

	input := paidInput{OrderNo: "late", TradeNo: "late-payment", Channel: model.ChannelWechat, Amount: plan.SalePrice - 1}
	granted, err := s.MarkPaidAndGrant(ctx, input)
	require.ErrorIs(t, err, ErrAmountMismatch)
	require.False(t, granted)
	check("late", model.OrderStatusExpired)
	input.Amount = plan.SalePrice
	for _, want := range []bool{true, false} {
		granted, err = s.MarkPaidAndGrant(ctx, input)
		require.NoError(t, err)
		require.Equal(t, want, granted)
	}
	s.expirePendingOrders(ctx)
	check("late", model.OrderStatusPaid)
	var logs []model.EntitlementLog
	require.NoError(t, s.db.Where("user_id = ?", "member").Find(&logs).Error)
	require.Len(t, logs, 1)
	require.Equal(t, "vip", logs[0].EntitlementKey)
}

func TestExpiryScanPreservesRenewedAndPermanentGrants(t *testing.T) {
	s, _ := qualityFixture(t)
	now := time.Now().Truncate(time.Second)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	rows := []model.UserEntitlement{
		{UserID: "expired", ExpireAt: &past},
		{UserID: "renewed", ExpireAt: &past},
		{UserID: "permanent"},
	}
	for i := range rows {
		rows[i].StartAt = now.Add(-24 * time.Hour)
		rows[i].EntitlementKey = "vip"
		rows[i].IsActive = true
		rows[i].Version = 1
	}
	require.NoError(t, s.db.Create(&rows).Error)
	// A renewal lands after the worker has read its batch.
	require.NoError(t, s.db.Model(&model.UserEntitlement{}).Where("id = ?", rows[1].ID).
		Updates(map[string]any{"expire_at": future, "version": 2}).Error)
	require.NoError(t, expireOne(s.db, &rows[1], now))
	s.expireEntitlements(t.Context())
	s.expireEntitlements(t.Context())

	var active []string
	require.NoError(t, s.db.Model(&model.UserEntitlement{}).Where("is_active = ?", true).Pluck("user_id", &active).Error)
	require.ElementsMatch(t, []string{"renewed", "permanent"}, active)
	var logs []model.EntitlementLog
	require.NoError(t, s.db.Find(&logs).Error)
	require.Len(t, logs, 1)
	require.Equal(t, "expired", logs[0].UserID)
	require.Equal(t, model.EntitlementActionExpire, logs[0].Action)
	require.NotNil(t, logs[0].OldExpireAt)
	require.True(t, past.Equal(*logs[0].OldExpireAt))
}

func TestNotificationRecoveryHonorsRetryWindowAndLimit(t *testing.T) {
	s, _ := qualityFixture(t)
	require.NoError(t, s.db.AutoMigrate(&model.AppleNotification{}))
	old := time.Now().Add(-time.Hour)
	events := []model.AppleNotification{
		{NotificationID: "pending", Status: model.AppleNotificationPending, UpdatedAt: old},
		{NotificationID: "retry", Status: model.AppleNotificationFailed, UpdatedAt: old, Attempts: appleMaxAttempts - 1},
		{NotificationID: "recent", Status: model.AppleNotificationFailed, UpdatedAt: time.Now()},
		{NotificationID: "exhausted", Status: model.AppleNotificationFailed, UpdatedAt: old, Attempts: appleMaxAttempts},
		{NotificationID: "done", Status: model.AppleNotificationDone, UpdatedAt: old},
	}
	require.NoError(t, s.db.Create(&events).Error)
	// Run the scan synchronously without starting consumers or contacting Apple.
	s.requeuePendingNotifications(t.Context())
	require.Len(t, s.jobs, 2)
	require.Equal(t, events[0].ID, <-s.jobs)
	require.Equal(t, events[1].ID, <-s.jobs)
}
