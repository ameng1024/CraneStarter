package membership

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

// These tests exercise the registered routes with fixed local actors. No external channel is configured.
func membershipAPI(t *testing.T) (*Service, testhttp.API) {
	t.Helper()
	s, _ := qualityFixture(t)
	s.apple = nil
	require.NoError(t, s.db.AutoMigrate(&model.User{}, &model.VoucherCard{}))
	require.NoError(t, s.db.Create(&model.User{ID: "reader", Username: "reader"}).Error)
	r := gin.New()
	user := r.Group("/me", func(c *gin.Context) { c.Set("userID", "reader") })
	admin := r.Group("/admin", func(c *gin.Context) { c.Set("userID", "staff") })
	s.Register(r.Group("/public"), user, admin)
	s.RegisterCommerce(admin.Group("/refunds"), admin.Group("/reconcile"))
	return s, testhttp.API{T: t, Handler: r}
}

func TestMembershipCatalogAndEntitlementAPI(t *testing.T) {
	s, api := membershipAPI(t)
	var ent model.Entitlement
	api.JSON("POST", "/admin/entitlements", entitlementRequest{Key: "video", Name: "视频"}, &ent)
	entPath := fmt.Sprintf("/admin/entitlements/%d", ent.ID)
	api.JSON("PUT", entPath, entitlementUpdateRequest{Key: "new", Name: "视频课程"}, &ent)
	require.Equal(t, "video", ent.Key)
	require.Equal(t, "视频课程", ent.Name)
	var definition struct{ List []model.Entitlement }
	api.JSON("GET", "/admin/entitlements", nil, &definition)
	require.Len(t, definition.List, 1)
	require.True(t, definition.List[0].IsActive)
	req := planRequest{
		PlanKey: "weekly", Name: "周卡", Type: model.PlanTypeOneTime, DurationDays: 7,
		SalePrice: 500, EntitlementKeys: []string{"video", "video"}, AvailableChannels: []string{model.ChannelWechat}, ChannelSkus: map[string]string{model.ChannelWechat: "sku-weekly"},
	}
	var plan model.Plan
	api.JSON("POST", "/admin/plans", req, &plan)
	require.Equal(t, model.StringList{"video"}, plan.EntitlementKeys)
	require.Equal(t, model.StackAppend, plan.StackStrategy)
	planPath := fmt.Sprintf("/admin/plans/%d", plan.ID)
	req.PlanKey = "cannot_change"
	req.Name = "双周卡"
	req.DurationDays = 14
	api.JSON("PUT", planPath, req, &plan)
	require.Equal(t, "weekly", plan.PlanKey)
	var public struct{ List []PlanView }
	api.JSON("GET", "/public/plans?channel=wechat", nil, &public)
	require.Len(t, public.List, 1)
	require.Equal(t, 14, public.List[0].DurationDays)
	require.Equal(t, "sku-weekly", public.List[0].ChannelSku)
	const grants = "/admin/users/reader/entitlements"
	var items struct{ List []model.UserEntitlement }
	api.JSON("POST", grants+"/grant", adminGrantRequest{PlanKey: plan.PlanKey}, &items)
	require.Len(t, items.List, 1)
	require.NotNil(t, items.List[0].ExpireAt)
	first := *items.List[0].ExpireAt
	api.JSON("POST", grants+"/grant", adminGrantRequest{EntitlementKey: "video", Days: 3, Remark: "补偿"}, nil)
	api.JSON("GET", grants, nil, &items)
	require.Len(t, items.List, 1)
	require.NotNil(t, items.List[0].ExpireAt)
	require.WithinDuration(t, first.Add(72*time.Hour), *items.List[0].ExpireAt, time.Millisecond)
	for _, active := range []bool{false, true} {
		api.JSON("PATCH", grants+"/video", gin.H{"is_active": active}, nil)
		enabled, err := s.HasEntitlement(t.Context(), "reader", "video")
		require.NoError(t, err)
		require.Equal(t, active, enabled)
	}
	api.JSON("POST", grants+"/revoke", revokeRequest{EntitlementKey: "video", Remark: "测试到期"}, nil)
	var info CustomerInfoResponse
	api.JSON("GET", "/me/customer-info", nil, &info)
	require.Empty(t, info.ActiveKeys)
	var logs PageResult[model.EntitlementLog]
	api.JSON("GET", "/admin/entitlement-logs?user_id=reader", nil, &logs)
	require.EqualValues(t, 5, logs.Total)
	require.Len(t, logs.List, 5)
	for _, log := range logs.List {
		require.Equal(t, "staff", log.OperatorID)
	}
	api.JSON("DELETE", planPath, nil, nil)
	api.JSON("DELETE", entPath, nil, nil)
	api.JSON("GET", "/public/plans?channel=wechat", nil, &public)
	require.Empty(t, public.List)
	var catalog struct{ List []model.Plan }
	api.JSON("GET", "/admin/plans", nil, &catalog)
	require.Len(t, catalog.List, 2, "withdrawn plans stay in the admin catalog")
}

func TestPointsPurchaseAndWholeRefundAPI(t *testing.T) {
	s, api := membershipAPI(t)
	ctx := t.Context()
	_, err := s.points.Adjust(ctx, "reader", 50, "initial", "staff")
	require.NoError(t, err)
	var order OrderView
	api.JSON("POST", "/me/orders", createOrderRequest{PlanKey: "monthly", Channel: "points"}, &order)
	require.Equal(t, model.OrderStatusPaid, order.Status)
	require.EqualValues(t, 20, order.Points)
	require.Zero(t, order.Amount)
	check := func(balance int64, active bool) {
		t.Helper()
		account, err := s.points.GetAccount(ctx, "reader")
		require.NoError(t, err)
		require.Equal(t, balance, account.Balance)
		ok, err := s.HasEntitlement(ctx, "reader", "vip")
		require.NoError(t, err)
		require.Equal(t, active, ok)
	}
	check(30, true)
	var orders PageResult[OrderView]
	api.JSON("GET", "/me/orders?status=paid&page=0&page_size=101", nil, &orders)
	require.Equal(t, 1, orders.Page)
	require.Equal(t, 20, orders.PageSize)
	require.Len(t, orders.List, 1)
	require.Equal(t, order.OrderNo, orders.List[0].OrderNo)
	var admin PageResult[model.MembershipOrder]
	api.JSON("GET", "/admin/orders?user_id=reader&status=paid&channel=points&order_no="+order.OrderNo, nil, &admin)
	require.Len(t, admin.List, 1)
	require.EqualValues(t, 20, admin.List[0].PointsCost)
	var stats Stats
	api.JSON("GET", "/admin/stats", nil, &stats)
	require.EqualValues(t, 1, stats.ActiveMembers)
	require.Zero(t, stats.Revenue)
	require.Zero(t, stats.PaidOrders)
	api.Reject("POST", "/admin/refunds", createRefundRequest{OrderNo: order.OrderNo, Amount: 1, Reason: "partial"}, 400)
	check(30, true)
	var refund model.RefundRecord
	path := "/admin/orders/" + order.OrderNo
	api.JSON("POST", path+"/refund", refundRequest{}, &refund)
	require.Equal(t, model.RefundStatusSuccess, refund.Status)
	require.EqualValues(t, 20, refund.PointsRefund)
	api.Reject("POST", path+"/refund", refundRequest{}, 400)
	check(50, false)
	var detail model.MembershipOrder
	api.JSON("GET", path, nil, &detail)
	require.Equal(t, model.OrderStatusRefunded, detail.Status)
	var mine OrderView
	api.JSON("GET", "/me/orders/"+order.OrderNo, nil, &mine)
	require.Equal(t, detail.Status, mine.Status)
	require.EqualValues(t, 20, mine.Points)
}

func TestVoucherCanBeRedeemedOnce(t *testing.T) {
	s, api := membershipAPI(t)
	var batch struct{ List []model.VoucherCard }
	api.JSON("POST", "/admin/vouchers/batch", createVoucherRequest{PlanKey: "monthly", Count: 2, ExpireDays: 30, BatchNo: "holiday"}, &batch)
	require.Len(t, batch.List, 2)
	require.NotEqual(t, batch.List[0].CardCode, batch.List[1].CardCode)
	require.NotNil(t, batch.List[0].ExpireAt)
	var info CustomerInfoResponse
	input := redeemVoucherRequest{CardCode: batch.List[0].CardCode}
	api.JSON("POST", "/me/vouchers/redeem", input, &info)
	require.Equal(t, []string{"vip"}, info.ActiveKeys)
	api.Reject("POST", "/me/vouchers/redeem", input, 400)
	var used PageResult[model.VoucherCard]
	api.JSON("GET", "/admin/vouchers?batch_no=holiday&status=used", nil, &used)
	require.Len(t, used.List, 1)
	require.Equal(t, "reader", used.List[0].UsedUserID)
	require.NotNil(t, used.List[0].UsedAt)
	require.NoError(t, s.db.Model(&batch.List[1]).Update("expire_at", time.Now().Add(-time.Hour)).Error)
	api.Reject("POST", "/me/vouchers/redeem", redeemVoucherRequest{CardCode: batch.List[1].CardCode}, 400)
	_, total, err := s.ListEntitlementLogs(t.Context(), "reader", 0, 10)
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
}

func TestCashRefundLifecycleAPI(t *testing.T) {
	s, api := membershipAPI(t)
	now := time.Now()
	require.NoError(t, s.db.Create(&model.MembershipOrder{
		UserID: "reader", OrderNo: "paid", Amount: 550, Channel: model.ChannelWechat, Status: model.OrderStatusPaid, PaidAt: &now,
	}).Error)
	const refunds = "/admin/refunds"
	create := func(amount int64) string {
		t.Helper()
		var record model.RefundRecord
		api.JSON("POST", refunds, createRefundRequest{OrderNo: "paid", Amount: amount, Reason: "售后"}, &record)
		require.Equal(t, model.RefundStatusPending, record.Status)
		require.Equal(t, "staff", record.OperatorID)
		return refunds + "/" + record.RefundNo
	}
	a, b := create(200), create(350)
	api.Reject("POST", refunds, createRefundRequest{OrderNo: "paid", Amount: 1, Reason: "超出余额"}, 400)
	var pending PageResult[model.RefundRecord]
	api.JSON("GET", refunds+"?order_no=paid&channel=wechat&status=pending", nil, &pending)
	require.EqualValues(t, 2, pending.Total)
	api.JSON("POST", a+"/cancel", nil, nil)
	api.JSON("POST", b+"/finish", finishRefundRequest{Success: false, Remark: "渠道未受理"}, nil)
	var failed model.RefundRecord
	api.JSON("GET", b, nil, &failed)
	require.Equal(t, model.RefundStatusFailed, failed.Status)
	require.Equal(t, "渠道未受理", failed.Remark)
	replacement := create(300)
	api.JSON("POST", replacement+"/finish", finishRefundRequest{Success: true, ChannelRefundNo: "receipt"}, nil)
	api.Reject("POST", replacement+"/cancel", nil, 400)
	var summary struct {
		Pending    int64            `json:"pending_count"`
		Count      int64            `json:"refunded_count"`
		Amount     int64            `json:"refunded_amount"`
		ByCurrency map[string]int64 `json:"refunded_by_currency"`
	}
	api.JSON("GET", refunds+"/summary", nil, &summary)
	require.Zero(t, summary.Pending)
	require.EqualValues(t, 1, summary.Count)
	require.EqualValues(t, 300, summary.Amount)
	require.Equal(t, map[string]int64{"CNY": 300}, summary.ByCurrency)
	var order model.MembershipOrder
	api.JSON("GET", "/admin/orders/paid", nil, &order)
	require.Equal(t, model.OrderStatusPartiallyRefunded, order.Status)
	require.EqualValues(t, 300, order.RefundedAmount)
}

func TestReconciliationUploadAndDetailAPI(t *testing.T) {
	_, api := membershipAPI(t)
	const path = "/admin/reconcile/batches"
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	require.NoError(t, form.WriteField("channel", "wechat"))
	require.NoError(t, form.WriteField("bill_date", "2026-12-10"))
	part, err := form.CreateFormFile("file", "bill.csv")
	require.NoError(t, err)
	_, err = fmt.Fprint(part, "商户订单号,微信订单号,交易状态,订单金额(元)\nmissing,tx,SUCCESS,12.30\n总交易单数,1,12.30\n")
	require.NoError(t, err)
	require.NoError(t, form.Close())
	request := httptest.NewRequestWithContext(t.Context(), "POST", path, &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	var batch model.ReconcileBatch
	api.Do(request, 0, &batch)
	require.EqualValues(t, 1230, batch.TotalAmount)
	require.EqualValues(t, 1, batch.DiffCount)
	require.Equal(t, "bill.csv", batch.FileName)
	var batches PageResult[model.ReconcileBatch]
	api.JSON("GET", path+"?channel=wechat", nil, &batches)
	require.Len(t, batches.List, 1)
	require.Equal(t, batch.ID, batches.List[0].ID)
	single := fmt.Sprintf("%s/%d", path, batch.ID)
	var detail BatchDetail
	api.JSON("GET", single+"?diff_only=1", nil, &detail)
	require.Len(t, detail.Items, 1)
	require.Equal(t, model.ReconcileMissingLocal, detail.Items[0].DiffType)
	require.EqualValues(t, 1230, detail.Items[0].BillAmount)
	api.JSON("DELETE", single, nil, nil)
	api.Reject("GET", single, nil, 400)
	api.Reject("POST", path, nil, 400)
}

func TestMembershipRequestValidation(t *testing.T) {
	_, api := membershipAPI(t)
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{"POST", "/admin/plans", planRequest{Name: "bad", Type: model.PlanTypeOneTime}},
		{"PUT", "/admin/plans/bad", nil},
		{"DELETE", "/admin/entitlements/bad", nil},
		{"POST", "/admin/users/reader/entitlements/grant", adminGrantRequest{Days: 0}},
		{"PATCH", "/admin/users/reader/entitlements/vip", gin.H{}},
		{"POST", "/me/orders", gin.H{"plan_key": "monthly", "channel": "unknown"}},
		{"POST", "/me/orders", gin.H{"plan_key": "missing", "channel": "points"}},
		{"POST", "/me/orders", gin.H{"plan_key": "monthly", "channel": "apple"}},
		{"POST", "/me/apple/verify", gin.H{}},
		{"POST", "/me/vouchers/redeem", gin.H{}},
		{"POST", "/admin/vouchers/batch", createVoucherRequest{PlanKey: "monthly", Count: 501}},
		{"POST", "/admin/refunds", gin.H{}},
		{"GET", "/admin/refunds/missing", nil},
		{"GET", "/admin/reconcile/batches/bad", nil},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			a := api
			a.T = t
			a.Reject(tc.method, tc.path, tc.body, 400)
		})
	}
}

func TestAdminRefundCurrenciesAndMissingOrders(t *testing.T) {
	s, api := membershipAPI(t)
	const path = "/admin/refunds"
	orders := []model.MembershipOrder{
		{OrderNo: "local", UserID: "reader", Currency: "CNY", Channel: model.ChannelWechat, Status: model.OrderStatusPaid},
		{OrderNo: "foreign", UserID: "reader", Currency: "usd", Channel: model.ChannelApple, Status: model.OrderStatusPaid},
	}
	require.NoError(t, s.db.Create(&orders).Error)
	rows := []model.RefundRecord{
		{OrderID: orders[0].ID, OrderNo: "local", RefundNo: "one", Amount: 1200, Status: model.RefundStatusSuccess},
		{OrderID: orders[1].ID, OrderNo: "foreign", RefundNo: "two", Channel: model.ChannelApple, Amount: 399, Status: model.RefundStatusSuccess},
		{OrderID: orders[1].ID, OrderNo: "foreign", RefundNo: "three", Amount: 900, Status: model.RefundStatusPending},
		{OrderID: orders[1].ID, OrderNo: "foreign", RefundNo: "four", Amount: 900, Status: model.RefundStatusFailed},
		{OrderID: 999, OrderNo: "legacy", RefundNo: "orphan", Amount: 45, Status: model.RefundStatusSuccess},
		{OrderID: 998, OrderNo: "points", RefundNo: "points", PointsRefund: 400, Status: model.RefundStatusSuccess},
	}
	require.NoError(t, s.db.Create(&rows).Error)
	var result struct {
		Pending    int64            `json:"pending_count"`
		Count      int64            `json:"refunded_count"`
		Amount     int64            `json:"refunded_amount"`
		ByCurrency map[string]int64 `json:"refunded_by_currency"`
	}
	api.JSON("GET", path+"/summary", nil, &result)
	require.EqualValues(t, 1, result.Pending)
	require.EqualValues(t, 4, result.Count)
	require.EqualValues(t, 1200, result.Amount)
	require.Equal(t, map[string]int64{"CNY": 1200, "USD": 399, "": 45}, result.ByCurrency)
	var page PageResult[RefundView]
	api.JSON("GET", path+"?channel=apple&status=success&order_no=foreign", nil, &page)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.List, 1)
	require.Equal(t, "USD", page.List[0].Currency)
	require.Equal(t, "two", page.List[0].RefundNo)
	var detail RefundView
	api.JSON("GET", path+"/orphan", nil, &detail)
	require.Equal(t, "orphan", detail.RefundNo)
	require.Empty(t, detail.Currency)
}
