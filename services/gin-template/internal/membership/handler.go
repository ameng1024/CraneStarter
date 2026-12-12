package membership

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// Register 注册会员模块路由。public 为公开分组，user 为登录用户分组，admin 为管理端分组。
func (s *Service) Register(public, user, admin *gin.RouterGroup) {
	// 公开：付费墙、渠道回调
	public.GET("/plans", s.handleListPlans)
	public.POST("/callbacks/wechat", s.handleWechatCallback)
	public.POST("/callbacks/alipay", s.handleAlipayCallback)
	public.POST("/callbacks/apple", s.handleAppleCallback)

	// 登录用户
	user.GET("/customer-info", s.handleCustomerInfo)
	user.POST("/orders", s.handleCreateOrder)
	user.GET("/orders", s.handleListMyOrders)
	user.GET("/orders/:order_no", s.handleGetMyOrder)
	user.POST("/apple/verify", s.handleVerifyApple)
	user.POST("/vouchers/redeem", s.handleRedeemVoucher)

	// 管理端
	admin.GET("/plans", s.handleAdminListPlans)
	admin.POST("/plans", s.handleAdminCreatePlan)
	admin.PUT("/plans/:id", s.handleAdminUpdatePlan)
	admin.DELETE("/plans/:id", s.handleAdminDeletePlan)

	admin.GET("/entitlements", s.handleAdminListEntitlements)
	admin.POST("/entitlements", s.handleAdminCreateEntitlement)
	admin.PUT("/entitlements/:id", s.handleAdminUpdateEntitlement)
	admin.DELETE("/entitlements/:id", s.handleAdminDeleteEntitlement)

	admin.GET("/orders", s.handleAdminListOrders)
	admin.GET("/orders/:order_no", s.handleAdminGetOrder)
	admin.POST("/orders/:order_no/refund", s.handleAdminRefund)

	admin.GET("/users/:user_id/entitlements", s.handleAdminUserEntitlements)
	admin.POST("/users/:user_id/entitlements/grant", s.handleAdminGrant)
	admin.POST("/users/:user_id/entitlements/revoke", s.handleAdminRevoke)
	admin.PATCH("/users/:user_id/entitlements/:key", s.handleAdminSetActive)

	admin.GET("/entitlement-logs", s.handleAdminEntitlementLogs)
	admin.GET("/vouchers", s.handleAdminListVouchers)
	admin.POST("/vouchers/batch", s.handleAdminCreateVouchers)
	admin.GET("/stats", s.handleAdminStats)
	admin.POST("/reconcile/apple", s.handleAdminReconcileApple)
}

// RegisterCommerce 注册退款与支付对账接口，权限由传入的路由分组控制。
func (s *Service) RegisterCommerce(refunds, reconcile *gin.RouterGroup) {
	refunds.GET("", s.handleAdminListRefunds)
	refunds.GET("/summary", s.handleAdminRefundSummary)
	refunds.POST("", s.handleAdminCreateRefund)
	refunds.GET("/:refund_no", s.handleAdminGetRefund)
	refunds.POST("/:refund_no/finish", s.handleAdminFinishRefund)
	refunds.POST("/:refund_no/cancel", s.handleAdminCancelRefund)

	reconcile.GET("/batches", s.handleAdminListBatches)
	reconcile.POST("/batches", s.handleAdminImportBill)
	reconcile.GET("/batches/:id", s.handleAdminGetBatch)
	reconcile.DELETE("/batches/:id", s.handleAdminDeleteBatch)
}

// ---------------------------------------------------------------- 公开接口

// @Summary 可售会员套餐
// @Tags 会员
// @Produce json
// @Param channel query string false "销售渠道"
// @Success 200 {object} response.Response{data=object{list=[]PlanView}}
// @Router /api/v1/membership/plans [get]
func (s *Service) handleListPlans(c *gin.Context) {
	channel := c.Query("channel")
	items, err := s.ListSellablePlans(c.Request.Context(), channel)
	if err != nil {
		s.writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"list": items})
}

func (s *Service) handleWechatCallback(c *gin.Context) {
	err := s.HandleWechatNotify(c.Request.Context(), c.Request)
	if err != nil {
		s.logger.Warn("微信回调处理失败", "error", err)
		status := callbackErrorStatus(err)
		switch status {
		case http.StatusUnauthorized:
			c.JSON(status, gin.H{"code": "FAIL", "message": "验签失败"})
		case http.StatusServiceUnavailable:
			c.JSON(status, gin.H{"code": "FAIL", "message": "渠道未配置"})
		case http.StatusBadRequest:
			c.JSON(status, gin.H{"code": "FAIL", "message": "报文不合法"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"code": "FAIL", "message": "处理失败"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
}

func (s *Service) handleAlipayCallback(c *gin.Context) {
	err := s.HandleAlipayNotify(c.Request.Context(), c.Request)
	if err != nil {
		s.logger.Warn("支付宝回调处理失败", "error", err)
		c.String(http.StatusOK, "fail")
		return
	}
	c.String(http.StatusOK, "success")
}

func (s *Service) handleAppleCallback(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	if err := s.HandleAppleNotification(c.Request.Context(), body); err != nil {
		s.logger.Warn("苹果通知处理失败", "error", err)
		// 验签 / 报文问题直接拒绝，不让苹果反复重试；只有服务端故障才返回 500 触发重试
		switch callbackErrorStatus(err) {
		case http.StatusBadRequest:
			response.BadRequest(c, "通知校验失败")
		case http.StatusServiceUnavailable:
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": http.StatusServiceUnavailable, "message": "渠道未配置"})
		default:
			c.Status(http.StatusInternalServerError)
		}
		return
	}
	c.Status(http.StatusOK)
}

// ---------------------------------------------------------------- 用户接口

// @Summary 我的会员权益
// @Tags 会员
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=CustomerInfoResponse}
// @Router /api/v1/membership/customer-info [get]
func (s *Service) handleCustomerInfo(c *gin.Context) {
	userID := c.GetString("userID")
	data, err := s.CustomerInfo(c.Request.Context(), userID)
	if err != nil {
		s.writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, data)
}

type createOrderRequest struct {
	PlanKey string `json:"plan_key" binding:"required,max=64"`
	Channel string `json:"channel" binding:"required,oneof=wechat alipay apple points"`
}

// @Summary 创建会员订单
// @Tags 会员
// @Produce json
// @Security Bearer
// @Accept json
// @Param body body createOrderRequest true "套餐和支付渠道"
// @Success 200 {object} response.Response{data=OrderView}
// @Router /api/v1/membership/orders [post]
func (s *Service) handleCreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "下单参数不合法")
		return
	}
	view, err := s.CreateOrder(c.Request.Context(), c.GetString("userID"), CreateOrderInput{
		PlanKey: req.PlanKey,
		Channel: req.Channel,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, view)
}

func (s *Service) handleListMyOrders(c *gin.Context) {
	page, pageSize := parsePage(c)
	orders, total, err := s.ListOrders(c.Request.Context(), OrderFilter{
		UserID: c.GetString("userID"),
		Status: c.Query("status"),
	}, (page-1)*pageSize, pageSize)
	if err != nil {
		s.writeError(c, err)
		return
	}
	list := make([]OrderView, 0, len(orders))
	for i := range orders {
		list = append(list, toOrderView(&orders[i]))
	}
	response.Success(c, PageResult[OrderView]{Page: page, PageSize: pageSize, Total: total, List: list})
}

// @Summary 查询本人订单
// @Tags 会员
// @Produce json
// @Security Bearer
// @Param order_no path string true "订单号"
// @Success 200 {object} response.Response{data=OrderView}
// @Router /api/v1/membership/orders/{order_no} [get]
func (s *Service) handleGetMyOrder(c *gin.Context) {
	order, err := s.GetOrder(c.Request.Context(), c.GetString("userID"), c.Param("order_no"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, toOrderView(order))
}

type verifyAppleRequest struct {
	TransactionID string `json:"transaction_id" binding:"required,max=64"`
}

func (s *Service) handleVerifyApple(c *gin.Context) {
	var req verifyAppleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "缺少交易号")
		return
	}
	data, err := s.VerifyClientTransaction(c.Request.Context(), c.GetString("userID"), req.TransactionID)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, data)
}

type redeemVoucherRequest struct {
	CardCode string `json:"card_code" binding:"required,max=64"`
}

func (s *Service) handleRedeemVoucher(c *gin.Context) {
	var req redeemVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "卡密不能为空")
		return
	}
	if _, err := s.RedeemVoucher(c.Request.Context(), c.GetString("userID"), req.CardCode); err != nil {
		s.writeError(c, err)
		return
	}
	data, err := s.CustomerInfo(c.Request.Context(), c.GetString("userID"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, data)
}

// ---------------------------------------------------------------- 管理端：套餐

type planRequest struct {
	PlanKey           string            `json:"plan_key" binding:"omitempty,max=64"`
	Name              string            `json:"name" binding:"required,max=128"`
	Description       string            `json:"description" binding:"max=1000"`
	OriginalPrice     int64             `json:"original_price"`
	SalePrice         int64             `json:"sale_price"`
	PointsPrice       int64             `json:"points_price"`
	Type              string            `json:"type" binding:"required,oneof=subscription one_time consumable"`
	DurationDays      int               `json:"duration_days"`
	StackStrategy     string            `json:"stack_strategy" binding:"omitempty,oneof=append replace"`
	AvailableChannels []string          `json:"available_channels"`
	EntitlementKeys   []string          `json:"entitlement_keys"`
	ChannelSkus       map[string]string `json:"channel_skus"`
	Sort              int               `json:"sort"`
	IsActive          *bool             `json:"is_active"`
}

func (s *Service) handleAdminListPlans(c *gin.Context) {
	plans, err := s.ListPlans(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": plans})
}

func (s *Service) handleAdminCreatePlan(c *gin.Context) {
	var req planRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "套餐参数不合法")
		return
	}
	if strings.TrimSpace(req.PlanKey) == "" {
		response.BadRequest(c, "plan_key 不能为空")
		return
	}
	plan, err := s.CreatePlan(c.Request.Context(), PlanInput{
		PlanKey:           req.PlanKey,
		Name:              req.Name,
		Description:       req.Description,
		OriginalPrice:     req.OriginalPrice,
		SalePrice:         req.SalePrice,
		PointsPrice:       req.PointsPrice,
		Type:              req.Type,
		DurationDays:      req.DurationDays,
		StackStrategy:     req.StackStrategy,
		AvailableChannels: req.AvailableChannels,
		EntitlementKeys:   req.EntitlementKeys,
		ChannelSkus:       req.ChannelSkus,
		Sort:              req.Sort,
		IsActive:          req.IsActive,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, plan)
}

func (s *Service) handleAdminUpdatePlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "套餐 ID 不合法")
		return
	}
	var req planRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "套餐参数不合法")
		return
	}
	plan, err := s.UpdatePlan(c.Request.Context(), id, PlanInput{
		Name:              req.Name,
		Description:       req.Description,
		OriginalPrice:     req.OriginalPrice,
		SalePrice:         req.SalePrice,
		PointsPrice:       req.PointsPrice,
		Type:              req.Type,
		DurationDays:      req.DurationDays,
		StackStrategy:     req.StackStrategy,
		AvailableChannels: req.AvailableChannels,
		EntitlementKeys:   req.EntitlementKeys,
		ChannelSkus:       req.ChannelSkus,
		Sort:              req.Sort,
		IsActive:          req.IsActive,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, plan)
}

func (s *Service) handleAdminDeletePlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "套餐 ID 不合法")
		return
	}
	if err := s.DeletePlan(c.Request.Context(), id); err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"id": id})
}

// ---------------------------------------------------------------- 管理端：权益定义

type entitlementRequest struct {
	Key         string `json:"key" binding:"required,max=64"`
	Name        string `json:"name" binding:"required,max=128"`
	Description string `json:"description" binding:"max=1000"`
	IsActive    *bool  `json:"is_active"`
}

// entitlementUpdateRequest 更新时 key 不可改，仅为兼容旧客户端允许传入
type entitlementUpdateRequest struct {
	Key         string `json:"key" binding:"omitempty,max=64"`
	Name        string `json:"name" binding:"omitempty,max=128"`
	Description string `json:"description" binding:"max=1000"`
	IsActive    *bool  `json:"is_active"`
}

func (s *Service) handleAdminListEntitlements(c *gin.Context) {
	items, err := s.ListEntitlements(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (s *Service) handleAdminCreateEntitlement(c *gin.Context) {
	var req entitlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "权益参数不合法")
		return
	}
	item, err := s.CreateEntitlement(c.Request.Context(), EntitlementInput{
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    req.IsActive,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, item)
}

func (s *Service) handleAdminUpdateEntitlement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "权益 ID 不合法")
		return
	}
	var req entitlementUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "权益参数不合法")
		return
	}
	item, err := s.UpdateEntitlement(c.Request.Context(), id, EntitlementInput{
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    req.IsActive,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, item)
}

func (s *Service) handleAdminDeleteEntitlement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "权益 ID 不合法")
		return
	}
	if err := s.DeleteEntitlement(c.Request.Context(), id); err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"id": id})
}

// ---------------------------------------------------------------- 管理端：订单与用户权益

func (s *Service) handleAdminListOrders(c *gin.Context) {
	page, pageSize := parsePage(c)
	orders, total, err := s.ListOrders(c.Request.Context(), OrderFilter{
		UserID:  c.Query("user_id"),
		Status:  c.Query("status"),
		Channel: c.Query("channel"),
		OrderNo: c.Query("order_no"),
	}, (page-1)*pageSize, pageSize)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, PageResult[model.MembershipOrder]{
		Page: page, PageSize: pageSize, Total: total, List: orders,
	})
}

func (s *Service) handleAdminGetOrder(c *gin.Context) {
	order, err := s.GetOrder(c.Request.Context(), "", c.Param("order_no"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, order)
}

type refundRequest struct {
	Reason string `json:"reason" binding:"omitempty,max=200"`
}

// handleAdminRefund 登记退款：微信 / 支付宝退款在商户后台发起后，用它把本地订单与权益同步过来。
func (s *Service) handleAdminRefund(c *gin.Context) {
	var req refundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数不合法")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "后台登记退款"
	}
	record, err := s.CreateRefund(c.Request.Context(), CreateRefundInput{
		OrderNo:    c.Param("order_no"),
		Reason:     reason,
		OperatorID: c.GetString("userID"),
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, record)
}

func (s *Service) handleAdminUserEntitlements(c *gin.Context) {
	items, err := s.ListUserEntitlements(c.Request.Context(), c.Param("user_id"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

type adminGrantRequest struct {
	PlanKey        string `json:"plan_key" binding:"omitempty,max=64"`
	EntitlementKey string `json:"entitlement_key" binding:"omitempty,max=64"`
	Days           int    `json:"days" binding:"omitempty,gte=1,lte=36500"`
	Remark         string `json:"remark" binding:"omitempty,max=500"`
}

func (s *Service) handleAdminGrant(c *gin.Context) {
	var req adminGrantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "发放参数不合法")
		return
	}
	operator := c.GetString("userID")
	if err := s.AdminGrant(c.Request.Context(), c.Param("user_id"), GrantInput{
		PlanKey:        req.PlanKey,
		EntitlementKey: req.EntitlementKey,
		Days:           req.Days,
		Remark:         req.Remark,
	}, operator); err != nil {
		s.writeError(c, err)
		return
	}
	items, err := s.ListUserEntitlements(c.Request.Context(), c.Param("user_id"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

type revokeRequest struct {
	EntitlementKey string `json:"entitlement_key" binding:"required,max=64"`
	Remark         string `json:"remark" binding:"omitempty,max=500"`
}

func (s *Service) handleAdminRevoke(c *gin.Context) {
	var req revokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "收回参数不合法")
		return
	}
	if err := s.AdminRevoke(c.Request.Context(), c.Param("user_id"), req.EntitlementKey, req.Remark, c.GetString("userID")); err != nil {
		s.writeError(c, err)
		return
	}
	items, err := s.ListUserEntitlements(c.Request.Context(), c.Param("user_id"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

type setActiveRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

func (s *Service) handleAdminSetActive(c *gin.Context) {
	var req setActiveRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.IsActive == nil {
		response.BadRequest(c, "参数不合法")
		return
	}
	if err := s.AdminSetActive(c.Request.Context(), c.Param("user_id"), c.Param("key"), *req.IsActive, c.GetString("userID")); err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

func (s *Service) handleAdminEntitlementLogs(c *gin.Context) {
	page, pageSize := parsePage(c)
	logs, total, err := s.ListEntitlementLogs(c.Request.Context(), c.Query("user_id"), (page-1)*pageSize, pageSize)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, PageResult[model.EntitlementLog]{
		Page: page, PageSize: pageSize, Total: total, List: logs,
	})
}

// ---------------------------------------------------------------- 管理端：卡密与统计

func (s *Service) handleAdminListVouchers(c *gin.Context) {
	page, pageSize := parsePage(c)
	cards, total, err := s.ListVouchers(c.Request.Context(), c.Query("batch_no"), c.Query("status"), (page-1)*pageSize, pageSize)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, PageResult[model.VoucherCard]{
		Page: page, PageSize: pageSize, Total: total, List: cards,
	})
}

type createVoucherRequest struct {
	PlanKey    string `json:"plan_key" binding:"required,max=64"`
	Count      int    `json:"count" binding:"required,gte=1,lte=500"`
	ExpireDays int    `json:"expire_days" binding:"omitempty,gte=0,lte=3650"`
	BatchNo    string `json:"batch_no" binding:"omitempty,max=64"`
}

func (s *Service) handleAdminCreateVouchers(c *gin.Context) {
	var req createVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "生成卡密参数不合法")
		return
	}
	cards, err := s.CreateVoucherBatch(c.Request.Context(), CreateVoucherInput{
		PlanKey:    req.PlanKey,
		Count:      req.Count,
		ExpireDays: req.ExpireDays,
		BatchNo:    req.BatchNo,
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": cards})
}

func (s *Service) handleAdminStats(c *gin.Context) {
	stats, err := s.Overview(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, stats)
}

func (s *Service) handleAdminReconcileApple(c *gin.Context) {
	if err := s.ReconcileApple(c.Request.Context()); err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

// ---------------------------------------------------------------- 工具

func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

func toOrderView(order *model.MembershipOrder) OrderView {
	return OrderView{
		OrderNo:   order.OrderNo,
		PlanKey:   order.PlanKey,
		Title:     order.Title,
		Channel:   order.Channel,
		Amount:    order.Amount,
		Points:    order.PointsCost,
		Currency:  order.Currency,
		Status:    order.Status,
		ExpireAt:  order.ExpireAt,
		CreatedAt: order.CreatedAt,
	}
}

// callbackErrorStatus 把渠道回调的错误翻译成对渠道有意义的状态码：
// 报文 / 验签问题 → 400（不重试），未配置 → 503，其他 → 500（让渠道重试）。
func callbackErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrInvalidSignature):
		return http.StatusUnauthorized
	case errors.Is(err, ErrInvalidParam):
		return http.StatusBadRequest
	case errors.Is(err, ErrAppleNotConfigured), errors.Is(err, ErrPaymentNotConfigured):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// ---------------------------------------------------------------- 退款 / 对账

type createRefundRequest struct {
	OrderNo string `json:"order_no" binding:"required,max=64"`
	Amount  int64  `json:"amount"`
	Reason  string `json:"reason" binding:"required,max=200"`
	Remark  string `json:"remark" binding:"max=500"`
}

// @Summary 申请退款
// @Tags 退款
// @Produce json
// @Security Bearer
// @Accept json
// @Param body body createRefundRequest true "金额以分为单位"
// @Success 200 {object} response.Response{data=model.RefundRecord}
// @Router /api/v1/system/refunds [post]
func (s *Service) handleAdminCreateRefund(c *gin.Context) {
	var req createRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数不合法：订单号与退款原因必填")
		return
	}
	record, err := s.CreateRefund(c.Request.Context(), CreateRefundInput{
		OrderNo:    req.OrderNo,
		Amount:     req.Amount,
		Reason:     req.Reason,
		Remark:     req.Remark,
		OperatorID: c.GetString("userID"),
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, record)
}

func (s *Service) handleAdminListRefunds(c *gin.Context) {
	page, size := parsePage(c)
	list, total, err := s.ListRefunds(c.Request.Context(), RefundFilter{
		Status:  c.Query("status"),
		Channel: c.Query("channel"),
		OrderNo: c.Query("order_no"),
		Keyword: c.Query("keyword"),
	}, (page-1)*size, size)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": list, "total": total, "page": page, "page_size": size})
}

func (s *Service) handleAdminGetRefund(c *gin.Context) {
	record, err := s.GetRefund(c.Request.Context(), c.Param("refund_no"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, record)
}

type finishRefundRequest struct {
	Success         bool   `json:"success"`
	ChannelRefundNo string `json:"channel_refund_no" binding:"max=128"`
	Remark          string `json:"remark" binding:"max=500"`
}

// @Summary 确认退款结果
// @Tags 退款
// @Produce json
// @Security Bearer
// @Accept json
// @Param refund_no path string true "退款单号"
// @Param body body finishRefundRequest true "渠道结果"
// @Success 200 {object} response.Response{data=model.RefundRecord}
// @Router /api/v1/system/refunds/{refund_no}/finish [post]
func (s *Service) handleAdminFinishRefund(c *gin.Context) {
	var req finishRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数不合法")
		return
	}
	record, err := s.FinishRefund(c.Request.Context(), c.Param("refund_no"), req.Success, req.ChannelRefundNo, req.Remark, c.GetString("userID"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, record)
}

func (s *Service) handleAdminCancelRefund(c *gin.Context) {
	record, err := s.CancelRefund(c.Request.Context(), c.Param("refund_no"), c.GetString("userID"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, record)
}

func (s *Service) handleAdminRefundSummary(c *gin.Context) {
	data, err := s.RefundSummary(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, data)
}

func (s *Service) handleAdminListBatches(c *gin.Context) {
	page, size := parsePage(c)
	list, total, err := s.ListBatches(c.Request.Context(), c.Query("channel"), (page-1)*size, size)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": list, "total": total, "page": page, "page_size": size})
}

// @Summary 导入渠道账单
// @Tags 对账
// @Produce json
// @Security Bearer
// @Accept mpfd
// @Param channel formData string true "wechat 或 alipay"
// @Param bill_date formData string true "北京时间 YYYY-MM-DD"
// @Param file formData file true "CSV 最大 8 MiB"
// @Success 200 {object} response.Response{data=model.ReconcileBatch}
// @Router /api/v1/system/reconcile/batches [post]
func (s *Service) handleAdminImportBill(c *gin.Context) {
	channel := strings.TrimSpace(c.PostForm("channel"))
	billDate := strings.TrimSpace(c.PostForm("bill_date"))
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请上传账单 CSV 文件")
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxBillSize+1))
	if err != nil {
		response.BadRequest(c, "读取文件失败")
		return
	}
	batch, err := s.ImportBill(c.Request.Context(), ImportBillInput{
		Channel:    channel,
		BillDate:   billDate,
		FileName:   header.Filename,
		Content:    content,
		OperatorID: c.GetString("userID"),
	})
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, batch)
}

func (s *Service) handleAdminGetBatch(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "批次 ID 不合法")
		return
	}
	detail, err := s.GetBatch(c.Request.Context(), id, c.Query("diff_only") == "1")
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, detail)
}

func (s *Service) handleAdminDeleteBatch(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "批次 ID 不合法")
		return
	}
	if err := s.DeleteBatch(c.Request.Context(), id); err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

func (s *Service) writeError(c *gin.Context, err error) {
	switch {
	case err == nil:
		response.Success(c, gin.H{"ok": true})
	case errors.Is(err, ErrPlanReview),
		errors.Is(err, ErrPlanNotFound),
		errors.Is(err, ErrChannelNotAllowed),
		errors.Is(err, ErrOrderNotFound),
		errors.Is(err, ErrOrderNotPayable),
		errors.Is(err, ErrAmountMismatch),
		errors.Is(err, ErrTooManyPendingOrders),
		errors.Is(err, ErrEntitlementNotFound),
		errors.Is(err, ErrVoucherInvalid),
		errors.Is(err, ErrPaymentNotConfigured),
		errors.Is(err, ErrAppleNotConfigured),
		errors.Is(err, ErrInvalidSignature),
		errors.Is(err, ErrInvalidParam),
		errors.Is(err, ErrRefundNotFound),
		errors.Is(err, ErrRefundAmount),
		errors.Is(err, ErrRefundStatus),
		errors.Is(err, ErrOrderNotRefundable),
		errors.Is(err, ErrBillEmpty),
		errors.Is(err, ErrBillParse),
		errors.Is(err, ErrBatchNotMade):
		response.BadRequest(c, err.Error())
	default:
		s.logger.Error("会员模块内部错误", "error", err)
		response.InternalError(c, err)
	}
}
