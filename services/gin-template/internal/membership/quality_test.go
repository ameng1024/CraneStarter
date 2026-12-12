package membership

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/points"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func qualityFixture(t *testing.T) (*Service, *model.Plan) {
	t.Helper()
	db := testdb.Open(t, &model.Plan{}, &model.Entitlement{}, &model.MembershipOrder{}, &model.UserEntitlement{}, &model.EntitlementLog{}, &model.RefundRecord{}, &model.ReconcileBatch{}, &model.ReconcileItem{}, &model.PointsAccount{}, &model.PointsRule{}, &model.PointsTransaction{})
	s := New(db, nil, points.New(db))
	s.apple = &appleService{db: db, svc: s, logger: s.logger, revokeOnRefund: true}
	plan := &model.Plan{PlanKey: "monthly", Name: "月卡", DurationDays: 30, SalePrice: 1000, PointsPrice: 20, EntitlementKeys: model.StringList{"vip"}, AvailableChannels: model.StringList{model.ChannelApple}, ChannelSkus: model.StringMap{model.ChannelApple: "monthly.sku"}, IsActive: true}
	require.NoError(t, db.Create(plan).Error)
	return s, plan
}

func TestSnapshotRefundReplay(t *testing.T) {
	s, plan := qualityFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for _, id := range []string{"first", "second"} {
		order := &model.MembershipOrder{UserID: "user", OrderNo: id, Channel: model.ChannelWechat, Amount: 1000, Status: model.OrderStatusPending, PlanKey: plan.PlanKey, PlanSnapshot: plan}
		require.NoError(t, s.db.Create(order).Error)
	}
	require.NoError(t, s.db.Model(plan).Updates(map[string]any{"duration_days": 3, "is_active": false}).Error)
	for _, id := range []string{"first", "second"} {
		input := paidInput{OrderNo: id, TradeNo: "tx-" + id, Channel: model.ChannelWechat, Amount: 1000}
		paid, err := s.MarkPaidAndGrant(ctx, input)
		require.NoError(t, err)
		require.True(t, paid)
		paid, err = s.MarkPaidAndGrant(ctx, input)
		require.NoError(t, err)
		require.False(t, paid)
	}
	var item model.UserEntitlement
	require.NoError(t, s.db.First(&item).Error)
	require.WithinDuration(t, time.Now().Add(60*24*time.Hour), *item.ExpireAt, 10*time.Second)
	create := func(amount int64) (*model.RefundRecord, error) {
		return s.CreateRefund(ctx, CreateRefundInput{OrderNo: "first", Reason: "test", Amount: amount})
	}
	first, err := create(400)
	require.NoError(t, err)
	_, err = create(601)
	require.ErrorIs(t, err, ErrRefundAmount)
	second, err := create(0)
	require.NoError(t, err)
	require.EqualValues(t, 600, second.Amount)
	_, err = s.FinishRefund(ctx, first.RefundNo, true, "refund-1", "", "")
	require.NoError(t, err)
	_, err = s.FinishRefund(ctx, second.RefundNo, true, "refund-1", "", "")
	require.ErrorIs(t, err, ErrRefundStatus)
	require.NoError(t, s.RefundOrder(ctx, "first", model.ChannelWechat, "confirmed"))
	require.NoError(t, s.RefundOrder(ctx, "first", model.ChannelWechat, "confirmed"))
	_, err = s.FinishRefund(ctx, second.RefundNo, true, "refund-2", "", "")
	require.ErrorIs(t, err, ErrRefundStatus)
	var sum int64
	require.NoError(t, s.db.Model(&model.RefundRecord{}).Where("status = ?", model.RefundStatusSuccess).Select("sum(amount)").Scan(&sum).Error)
	require.EqualValues(t, 1000, sum)
	require.NoError(t, s.db.First(&item).Error)
	require.True(t, item.IsActive)
	require.WithinDuration(t, time.Now().Add(30*24*time.Hour), *item.ExpireAt, 10*time.Second)
	require.NoError(t, s.RefundOrder(ctx, "second", model.ChannelWechat, "confirmed"))
	require.NoError(t, s.db.First(&item).Error)
	require.False(t, item.IsActive)
}

func TestApplePurchaseAndLateExpiry(t *testing.T) {
	s, plan := qualityFixture(t)
	ctx := t.Context()
	view, err := s.CreateOrder(ctx, "user", CreateOrderInput{Channel: model.ChannelApple, PlanKey: plan.PlanKey})
	require.NoError(t, err)
	event := &appleTransaction{TransactionID: "first", OriginalTransactionID: "first", AppAccountToken: view.Pay.AppAccountToken, ProductID: "monthly.sku", Price: 3990, Currency: "USD", ExpiresDate: time.Now().Add(24 * time.Hour).UnixMilli()}
	require.NoError(t, s.apple.syncTransaction(ctx, event))
	require.NoError(t, s.apple.syncTransaction(ctx, event))
	var orders []model.MembershipOrder
	require.NoError(t, s.db.Find(&orders).Error)
	require.Len(t, orders, 1)
	require.Equal(t, view.OrderNo, orders[0].OrderNo)
	require.Equal(t, "USD", orders[0].Currency)
	require.EqualValues(t, 399, orders[0].Amount)
	var credits int64
	require.NoError(t, s.db.Model(&model.PointsTransaction{}).Count(&credits).Error)
	require.Zero(t, credits)
	require.Equal(t, model.OrderStatusPaid, orders[0].Status)
	renewal := *event
	renewal.TransactionID = "second"
	renewal.ExpiresDate = time.Now().Add(31 * 24 * time.Hour).UnixMilli()
	require.NoError(t, s.apple.syncTransaction(ctx, &renewal))
	event.ExpiresDate = time.Now().Add(-time.Hour).UnixMilli()
	require.NoError(t, s.apple.expireByTransaction(ctx, event))
	var item model.UserEntitlement
	require.NoError(t, s.db.First(&item).Error)
	require.True(t, item.IsActive)
	require.Equal(t, renewal.ExpiresDate, item.ExpireAt.UnixMilli())
	s.apple.lookup = func(_ context.Context, id string) (*appleTransaction, error) {
		if id == event.TransactionID {
			return event, nil
		}
		return &renewal, nil
	}
	require.NoError(t, s.ReconcileApple(ctx))
	require.NoError(t, s.db.First(&item).Error)
	require.True(t, item.IsActive)
	require.Equal(t, renewal.ExpiresDate, item.ExpireAt.UnixMilli())
	require.NoError(t, s.db.Model(&item).Update("expire_at", nil).Error)
	renewal.ExpiresDate = event.ExpiresDate
	require.NoError(t, s.apple.expireByTransaction(ctx, &renewal))
	require.NoError(t, s.db.First(&item).Error)
	require.Nil(t, item.ExpireAt)
	require.True(t, item.IsActive)
}

func TestAppleReconcileVisitsSecondPage(t *testing.T) {
	s, _ := qualityFixture(t)
	var rows []model.MembershipOrder
	for i := 0; i < 201; i++ {
		id := fmt.Sprint(i)
		rows = append(rows, model.MembershipOrder{OrderNo: id, ChannelTradeNo: id, Status: model.OrderStatusPaid, Channel: model.ChannelApple})
	}
	require.NoError(t, s.db.CreateInBatches(rows, 50).Error)
	seen := map[string]int{}
	s.apple.lookup = func(_ context.Context, id string) (*appleTransaction, error) {
		seen[id]++
		if id == "1" {
			return nil, errors.New("simulated lookup failure")
		}
		return &appleTransaction{TransactionID: id}, nil
	}
	err := s.ReconcileApple(t.Context())
	require.ErrorContains(t, err, "1 笔待补查")
	require.Len(t, seen, 201)
	require.Equal(t, 1, seen["200"])
}

func TestBillReimportPreservesEarlierBatch(t *testing.T) {
	s, _ := qualityFixture(t)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, shanghai)
	require.NoError(t, s.db.Create(&model.MembershipOrder{OrderNo: "local", ChannelTradeNo: "tx", Status: model.OrderStatusPaid, Channel: model.ChannelWechat, Amount: 990, PaidAt: &now}).Error)
	const header = "商户订单号,微信订单号,交易状态,订单金额(元)\n"
	const line = "other,tx,SUCCESS,9.90\n"
	load := func(body string) (*model.ReconcileBatch, error) {
		return s.ImportBill(t.Context(), ImportBillInput{Channel: model.ChannelWechat, BillDate: "2026-12-10", Content: []byte(header + body)})
	}
	initial, err := load(line)
	require.NoError(t, err)
	require.Equal(t, 1, initial.MatchedCount)
	require.NotNil(t, initial.MatchedAmount)
	require.EqualValues(t, 990, *initial.MatchedAmount)
	require.Zero(t, initial.DiffCount)
	for _, body := range []string{line + "incomplete\n", line + line, line + "总交易单数,2\n", line + "bad,tx,SUCCESS,abc\n"} {
		_, err = load(body)
		require.Error(t, err)
	}
	var current model.ReconcileBatch
	require.NoError(t, s.db.Where("archived_at IS NULL").First(&current).Error)
	require.Equal(t, initial.ID, current.ID)
	updated, err := load("local,tx,CLOSED,9.90\n")
	require.NoError(t, err)
	require.Equal(t, 1, updated.DiffCount)
	require.NoError(t, s.db.First(&current).Error)
	require.NotNil(t, current.ArchivedAt)
}

func TestRefundRestoresPreviousGrant(t *testing.T) {
	for _, days := range []int{7, 9999} {
		t.Run(fmt.Sprint(days), func(t *testing.T) {
			s, plan := qualityFixture(t)
			ctx := t.Context()
			for _, id := range []string{"base", "replace"} {
				if id == "replace" {
					plan.DurationDays = days
					plan.StackStrategy = model.StackReplace
				}
				order := model.MembershipOrder{OrderNo: id, UserID: "user", Channel: model.ChannelWechat, PlanKey: plan.PlanKey, PlanSnapshot: plan, Status: model.OrderStatusPending, Amount: 200}
				require.NoError(t, s.db.Create(&order).Error)
				_, err := s.MarkPaidAndGrant(ctx, paidInput{Channel: order.Channel, OrderNo: id, TradeNo: id, Amount: order.Amount})
				require.NoError(t, err)
			}
			pending, err := s.CreateRefund(ctx, CreateRefundInput{OrderNo: "replace", Reason: "cancel"})
			require.NoError(t, err)
			_, err = s.CancelRefund(ctx, pending.RefundNo, "operator")
			require.NoError(t, err)
			confirmed, err := s.CreateRefund(ctx, CreateRefundInput{OrderNo: "replace", Reason: "confirmed"})
			require.NoError(t, err)
			_, err = s.FinishRefund(ctx, confirmed.RefundNo, true, "confirmed", "", "")
			require.NoError(t, err)
			var item model.UserEntitlement
			require.NoError(t, s.db.First(&item).Error)
			require.NotNil(t, item.ExpireAt)
			require.WithinDuration(t, time.Now().Add(30*24*time.Hour), *item.ExpireAt, 10*time.Second)
		})
	}
}

func TestLegacyOrderNeedsReviewAndDisabledPlanStaysHidden(t *testing.T) {
	s, plan := qualityFixture(t)
	ctx := t.Context()
	legacy := model.MembershipOrder{OrderNo: "old", UserID: "user", PlanKey: plan.PlanKey, Channel: model.ChannelWechat, Status: model.OrderStatusPending, Amount: 100, CreatedAt: time.Now().Add(-time.Hour)}
	require.NoError(t, s.db.Create(&legacy).Error)
	_, err := s.MarkPaidAndGrant(ctx, paidInput{Channel: legacy.Channel, OrderNo: legacy.OrderNo, TradeNo: "trade", Amount: 100})
	require.ErrorIs(t, err, ErrPlanReview)
	require.NoError(t, s.db.First(&legacy).Error)
	require.NotEmpty(t, legacy.ReviewReason)
	require.Equal(t, model.OrderStatusPending, legacy.Status)
	off := false
	inactive, err := s.CreateEntitlement(ctx, EntitlementInput{Key: "inactive", Name: "停用", IsActive: &off})
	require.NoError(t, err)
	require.NoError(t, s.db.First(inactive).Error)
	require.False(t, inactive.IsActive)
	_, err = s.CreateEntitlement(ctx, EntitlementInput{Key: "vip", Name: "会员"})
	require.NoError(t, err)
	disabled, err := s.CreatePlan(ctx, PlanInput{PlanKey: "hidden", Name: "停用", Type: model.PlanTypeOneTime, DurationDays: 1, EntitlementKeys: []string{"vip"}, AvailableChannels: []string{model.ChannelApple}, ChannelSkus: map[string]string{model.ChannelApple: "hidden.sku"}, IsActive: &off})
	require.NoError(t, err)
	require.NoError(t, s.db.First(disabled).Error)
	require.False(t, disabled.IsActive)
	list, err := s.ListSellablePlans(ctx, model.ChannelApple)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, plan.PlanKey, list[0].PlanKey)
}

func TestParallelBillImportHasOneCurrentBatch(t *testing.T) {
	s, _ := qualityFixture(t)
	if s.db.Dialector.Name() != "postgres" {
		t.Skip("requires PostgreSQL advisory locks")
	}
	pool, err := s.db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(3)
	results := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() {
			_, err := s.ImportBill(t.Context(), ImportBillInput{Channel: model.ChannelWechat, BillDate: "2026-12-10", Content: []byte("商户订单号,交易状态,订单金额\norder,SUCCESS,10.00\n")})
			results <- err
		}()
	}
	for i := 0; i < 3; i++ {
		require.NoError(t, <-results)
	}
	var active, all int64
	require.NoError(t, s.db.Model(&model.ReconcileBatch{}).Where("archived_at IS NULL").Count(&active).Error)
	require.NoError(t, s.db.Model(&model.ReconcileBatch{}).Count(&all).Error)
	require.EqualValues(t, 1, active)
	require.EqualValues(t, 3, all)
}

func TestMalformedBillCannotReplace(t *testing.T) {
	_, err := ParseBill(make([]byte, maxBillSize+1))
	require.ErrorIs(t, err, ErrBillParse)
	for _, status := range []string{"", "退款失败", "UNSUCCESSFUL", "UNKNOWN"} {
		require.Equal(t, billStatusOther, normalizeBillStatus(status))
	}
}
