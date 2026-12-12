package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/presence"
)

// DashboardService 业务数据看板
type DashboardService interface {
	Overview(ctx context.Context) (*dto.DashboardOverviewResponse, error)
}

type dashboardService struct {
	db       *gorm.DB
	presence *presence.Service
}

// NewDashboardService 创建业务看板服务实例
func NewDashboardService(db *gorm.DB, presenceService *presence.Service) DashboardService {
	return &dashboardService{db: db, presence: presenceService}
}

// dashboardTrendDays 趋势天数
const dashboardTrendDays = 14

func (s *dashboardService) Overview(ctx context.Context) (*dto.DashboardOverviewResponse, error) {
	now := time.Now().In(time.FixedZone("CST", 8*3600))
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	users, err := s.userMetrics(ctx, todayStart)
	if err != nil {
		return nil, err
	}
	revenue, err := s.revenueMetrics(ctx, todayStart, users.Total)
	if err != nil {
		return nil, err
	}
	trend, err := s.trend(ctx, todayStart, dashboardTrendDays)
	if err != nil {
		return nil, err
	}
	plans, err := s.planMetrics(ctx)
	if err != nil {
		return nil, err
	}

	var online *int
	if s.presence != nil {
		if stats, err := s.presence.Stats(ctx); err == nil {
			online = &stats.Total
		}
	}

	return &dto.DashboardOverviewResponse{
		GeneratedAt: now.Format(time.RFC3339),
		Online:      online,
		Users:       *users,
		Revenue:     *revenue,
		Trend:       trend,
		Plans:       plans,
	}, nil
}

func (s *dashboardService) userMetrics(ctx context.Context, todayStart time.Time) (*dto.DashboardUserMetrics, error) {
	var metrics dto.DashboardUserMetrics
	base := s.db.WithContext(ctx).Model(&model.User{})
	if err := base.Count(&metrics.Total).Error; err != nil {
		return nil, err
	}
	countSince := func(since time.Time) (int64, error) {
		var count int64
		err := s.db.WithContext(ctx).Model(&model.User{}).
			Where("created_at >= ?", since).
			Count(&count).Error
		return count, err
	}

	var err error
	if metrics.NewToday, err = countSince(todayStart); err != nil {
		return nil, err
	}
	if metrics.New7d, err = countSince(todayStart.AddDate(0, 0, -6)); err != nil {
		return nil, err
	}
	if metrics.New30d, err = countSince(todayStart.AddDate(0, 0, -29)); err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (s *dashboardService) revenueMetrics(ctx context.Context, todayStart time.Time, totalUsers int64) (*dto.DashboardRevenueMetrics, error) {
	type aggregate struct {
		Total       int64
		PaidOrders  int64
		PayingUsers int64
	}
	var all aggregate
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Select("COALESCE(SUM(amount - refunded_amount), 0) AS total, COUNT(*) AS paid_orders, COUNT(DISTINCT user_id) AS paying_users").
		Where(model.NetCashCondition).
		Scan(&all).Error; err != nil {
		return nil, err
	}

	var last30 aggregate
	since := todayStart.AddDate(0, 0, -29)
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Select("COALESCE(SUM(amount - refunded_amount), 0) AS total, COUNT(*) AS paid_orders, COUNT(DISTINCT user_id) AS paying_users").
		Where(model.NetCashCondition).Where("paid_at >= ?", since).
		Scan(&last30).Error; err != nil {
		return nil, err
	}

	metrics := &dto.DashboardRevenueMetrics{
		Total:       all.Total,
		Last30d:     last30.Total,
		PaidOrders:  all.PaidOrders,
		Orders30d:   last30.PaidOrders,
		PayingUsers: all.PayingUsers,
	}
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Select("currency, SUM(amount) AS gross, SUM(refunded_amount) AS refunded, SUM(amount - refunded_amount) AS net").
		Where("channel <> ? AND status IN ? AND amount > 0", model.ChannelPoints, []string{model.OrderStatusPaid, model.OrderStatusPartiallyRefunded, model.OrderStatusRefunded}).
		Group("currency").Order("currency").Scan(&metrics.Currencies).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).Where("channel = ? AND status = ?", model.ChannelPoints, model.OrderStatusPaid).Count(&metrics.PointsOrders).Error; err != nil {
		return nil, err
	}
	if totalUsers > 0 {
		metrics.ConversionRate = round2(float64(all.PayingUsers) / float64(totalUsers) * 100)
	}
	if all.PayingUsers > 0 {
		metrics.Arppu = round2(float64(all.Total) / float64(all.PayingUsers) / 100)
	}
	return metrics, nil
}

func (s *dashboardService) trend(ctx context.Context, todayStart time.Time, days int) ([]dto.DashboardTrendPoint, error) {
	since := todayStart.AddDate(0, 0, -(days - 1))

	type userRow struct {
		Day   time.Time
		Count int64
	}
	var userRows []userRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date_trunc('day', created_at AT TIME ZONE 'Asia/Shanghai') AS day, COUNT(*) AS count
		FROM users
		WHERE deleted_at IS NULL AND created_at >= ?
		GROUP BY 1 ORDER BY 1`, since).Scan(&userRows).Error; err != nil {
		return nil, err
	}

	type orderRow struct {
		Day    time.Time
		Count  int64
		Amount int64
	}
	var orderRows []orderRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT date_trunc('day', paid_at AT TIME ZONE 'Asia/Shanghai') AS day,
		       COUNT(*) AS count,
		       COALESCE(SUM(amount - refunded_amount), 0) AS amount
		FROM membership_orders
		WHERE `+model.NetCashCondition+` AND paid_at >= ?
		GROUP BY 1 ORDER BY 1`, since).Scan(&orderRows).Error; err != nil {
		return nil, err
	}

	userByDay := make(map[string]int64, len(userRows))
	for _, row := range userRows {
		userByDay[row.Day.Format("2006-01-02")] = row.Count
	}
	orderByDay := make(map[string]orderRow, len(orderRows))
	for _, row := range orderRows {
		orderByDay[row.Day.Format("2006-01-02")] = row
	}

	points := make([]dto.DashboardTrendPoint, 0, days)
	for i := 0; i < days; i++ {
		day := since.AddDate(0, 0, i).Format("2006-01-02")
		order := orderByDay[day]
		points = append(points, dto.DashboardTrendPoint{
			Date:       day,
			NewUsers:   userByDay[day],
			Revenue:    order.Amount,
			PaidOrders: order.Count,
		})
	}
	return points, nil
}

func (s *dashboardService) planMetrics(ctx context.Context) ([]dto.DashboardPlanMetric, error) {
	type row struct {
		PlanKey string
		Title   string
		Orders  int64
		Amount  int64
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&model.MembershipOrder{}).
		Select("plan_key, MAX(title) AS title, COUNT(*) AS orders, COALESCE(SUM(amount - refunded_amount), 0) AS amount").
		Where(model.NetCashCondition).
		Group("plan_key").
		Order("amount DESC").
		Limit(10).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]dto.DashboardPlanMetric, len(rows))
	for i, item := range rows {
		out[i] = dto.DashboardPlanMetric{
			PlanKey:    item.PlanKey,
			Title:      item.Title,
			PaidOrders: item.Orders,
			Revenue:    item.Amount,
		}
	}
	return out, nil
}

func round2(value float64) float64 {
	return float64(int64(value*100+0.5)) / 100
}
