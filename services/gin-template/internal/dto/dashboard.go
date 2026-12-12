package dto

// DashboardUserMetrics 用户指标
type DashboardUserMetrics struct {
	Total    int64 `json:"total"`
	NewToday int64 `json:"new_today"`
	New7d    int64 `json:"new_7d"`
	New30d   int64 `json:"new_30d"`
}

// CurrencyRevenue 按币种分别统计收款、退款及净额。
type CurrencyRevenue struct {
	Currency string `json:"currency"`
	Gross    int64  `json:"gross"`
	Refunded int64  `json:"refunded"`
	Net      int64  `json:"net"`
}

// DashboardRevenueMetrics 人民币金额字段以分为单位。
type DashboardRevenueMetrics struct {
	Currencies     []CurrencyRevenue `json:"currencies"`
	PointsOrders   int64             `json:"points_orders"`
	Total          int64             `json:"total"`
	Last30d        int64             `json:"last_30d"`
	PaidOrders     int64             `json:"paid_orders"`
	Orders30d      int64             `json:"orders_30d"`
	PayingUsers    int64             `json:"paying_users"`
	ConversionRate float64           `json:"conversion_rate"`
	Arppu          float64           `json:"arppu"`
}

// DashboardTrendPoint 单日趋势
type DashboardTrendPoint struct {
	Date       string `json:"date"`
	NewUsers   int64  `json:"new_users"`
	Revenue    int64  `json:"revenue"`
	PaidOrders int64  `json:"paid_orders"`
}

// DashboardPlanMetric 套餐维度
type DashboardPlanMetric struct {
	PlanKey    string `json:"plan_key"`
	Title      string `json:"title"`
	PaidOrders int64  `json:"paid_orders"`
	Revenue    int64  `json:"revenue"`
}

// DashboardOverviewResponse 业务看板概览
type DashboardOverviewResponse struct {
	GeneratedAt string                  `json:"generated_at"`
	Online      *int                    `json:"online"`
	Users       DashboardUserMetrics    `json:"users"`
	Revenue     DashboardRevenueMetrics `json:"revenue"`
	Trend       []DashboardTrendPoint   `json:"trend"`
	Plans       []DashboardPlanMetric   `json:"plans"`
}
