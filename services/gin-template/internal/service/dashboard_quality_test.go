package service

import (
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestNetRevenueAndUnavailablePresence(t *testing.T) {
	if os.Getenv("CRANE_TEST_POSTGRES_DSN") == "" {
		t.Skip("requires PostgreSQL date_trunc")
	}
	db := testdb.Open(t, &model.User{}, &model.MembershipOrder{})
	now := time.Now()
	rows := []model.MembershipOrder{
		{OrderNo: "partial", Channel: model.ChannelWechat, Amount: 1000, RefundedAmount: 300, Status: model.OrderStatusPartiallyRefunded},
		{OrderNo: "full", Channel: model.ChannelWechat, Amount: 900, RefundedAmount: 900, Status: model.OrderStatusRefunded},
		{OrderNo: "points", Channel: model.ChannelPoints, Status: model.OrderStatusPaid},
		{OrderNo: "usd", Channel: model.ChannelApple, Amount: 200, Currency: "USD", Status: model.OrderStatusPaid},
	}
	for i := range rows {
		rows[i].UserID = rows[i].OrderNo
		rows[i].PaidAt = &now
	}
	require.NoError(t, db.Create(&rows).Error)
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer client.Close()
	online := presence.NewService(presence.NewRedisStore(client, time.Minute, 10), presence.Config{}, nil)
	svc := NewDashboardService(db, online)
	before, err := svc.Overview(t.Context())
	require.NoError(t, err)
	require.NotNil(t, before.Online)
	require.Zero(t, *before.Online)
	server.Close()
	out, err := svc.Overview(t.Context())
	require.NoError(t, err)
	require.Nil(t, out.Online)
	require.EqualValues(t, 700, out.Revenue.Total)
	require.EqualValues(t, 700, out.Revenue.Last30d)
	require.EqualValues(t, 1, out.Revenue.PayingUsers)
	require.EqualValues(t, 1, out.Revenue.PointsOrders)
	require.Len(t, out.Revenue.Currencies, 2)
	require.EqualValues(t, 1200, out.Revenue.Currencies[0].Refunded)
	require.EqualValues(t, 200, out.Revenue.Currencies[1].Net)
	require.EqualValues(t, 700, out.Trend[len(out.Trend)-1].Revenue)
	require.EqualValues(t, 700, out.Plans[0].Revenue)
}
