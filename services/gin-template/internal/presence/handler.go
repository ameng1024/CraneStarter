package presence

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// HandlerOptions 把鉴权、当前用户、IP 解析交给上层，避免这个包和你现有中间件耦合。
type HandlerOptions struct {
	// UIDFunc 从上下文取当前登录用户 ID，第二个返回值 false 表示未登录。
	UIDFunc func(*gin.Context) (string, bool)
	// AdminMiddleware 后台接口鉴权中间件，nil 表示不额外加（不推荐）。
	AdminMiddleware gin.HandlerFunc
	// ClientIP 可选，默认 c.ClientIP()。
	ClientIP func(*gin.Context) string
}

// Handler 在线状态 HTTP 层。
type Handler struct {
	svc  *Service
	opts HandlerOptions
}

// NewHandler 构造。
func NewHandler(svc *Service, opts HandlerOptions) *Handler {
	if opts.UIDFunc == nil {
		opts.UIDFunc = defaultUIDFunc
	}
	if opts.ClientIP == nil {
		opts.ClientIP = func(c *gin.Context) string { return c.ClientIP() }
	}
	return &Handler{svc: svc, opts: opts}
}

// Service 返回业务层，供清理任务等后台逻辑复用。
func (h *Handler) Service() *Service { return h.svc }

// Register 挂载路由。userGroup 需要已套登录中间件，adminGroup 需要已套管理员鉴权。
//
//	presence.NewHandler(svc, opts).Register(r.Group("/api/presence"), r.Group("/api/admin/presence"))
func (h *Handler) Register(userGroup, adminGroup gin.IRouter) {
	userGroup.POST("/heartbeat", h.Heartbeat)
	userGroup.POST("/offline", h.Offline)
	userGroup.GET("/devices", h.MyDevices)

	if adminGroup != nil {
		g := adminGroup
		if h.opts.AdminMiddleware != nil {
			g = adminGroup.Group("", h.opts.AdminMiddleware)
		}
		g.GET("/online", h.AdminList)
		g.GET("/count", h.AdminCount)
		g.GET("/stats", h.AdminStats)
		g.GET("/history", h.AdminHistory)
		g.GET("/users/:id/online", h.AdminUserStatus)
		g.DELETE("/users/:id/devices/:device", h.AdminKick)
		g.POST("/cleanup", h.AdminCleanup)
	}
}

// AdminHistory 在线人数历史曲线。?hours=24，默认 24 小时，最多 7 天。
func (h *Handler) AdminHistory(c *gin.Context) {
	hours := 24
	if raw := strings.TrimSpace(c.Query("hours")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			hours = n
		}
	}

	points, err := h.svc.History(c.Request.Context(), hours)
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线历史暂时不可用")
		return
	}
	ok200(c, gin.H{
		"points":           points,
		"hours":            hours,
		"interval_seconds": int(SampleInterval / time.Second),
		"generated_at":     time.Now().UTC(),
	})
}

func (h *Handler) Heartbeat(c *gin.Context) {
	uid, ok := h.opts.UIDFunc(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "未登录")
		return
	}
	var hb Heartbeat
	if err := c.ShouldBindJSON(&hb); err != nil {
		fail(c, http.StatusBadRequest, "心跳参数不合法")
		return
	}
	sn, err := h.svc.Heartbeat(c.Request.Context(), uid, hb, h.opts.ClientIP(c))
	switch {
	case errors.Is(err, ErrInvalidHeartbeat):
		fail(c, http.StatusBadRequest, "device_id 或 platform 不合法")
		return
	case errors.Is(err, ErrUnavailable):
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	case err != nil:
		fail(c, http.StatusInternalServerError, "内部错误")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"skipped": sn == nil, // true 表示命中限流，本次未写入
			"ttl":     int(h.svc.cfg.TTL.Seconds()),
		},
	})
}

func (h *Handler) Offline(c *gin.Context) {
	uid, ok := h.opts.UIDFunc(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "未登录")
		return
	}
	var req struct {
		DeviceID string `json:"device_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "device_id 必填")
		return
	}
	if err := h.svc.Offline(c.Request.Context(), uid, req.DeviceID); err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, gin.H{"device_id": req.DeviceID})
}

func (h *Handler) MyDevices(c *gin.Context) {
	uid, ok := h.opts.UIDFunc(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "未登录")
		return
	}
	list, err := h.svc.MyDevices(c.Request.Context(), uid)
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, gin.H{"online": len(list) > 0, "devices": list, "total": len(list)})
}

func (h *Handler) AdminList(c *gin.Context) {
	q := ListQuery{
		Platform:   Platform(strings.ToLower(strings.TrimSpace(c.Query("platform")))),
		AppVersion: strings.TrimSpace(c.Query("app_version")),
		Keyword:    strings.TrimSpace(c.Query("keyword")),
		Page:       atoiDefault(c.Query("page"), 1),
		PageSize:   atoiDefault(c.Query("page_size"), 20),
	}
	if uidStr := strings.TrimSpace(c.Query("user_id")); uidStr != "" {
		q.UserID = uidStr
	}
	if q.Platform != "" && !q.Platform.Valid() {
		fail(c, http.StatusBadRequest, "platform 不合法")
		return
	}
	res, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, res)
}

// AdminCount 菜单角标专用：只做 zcount，返回总数与平台分布。
func (h *Handler) AdminCount(c *gin.Context) {
	byPlatform, total, err := h.svc.OnlineSummary(c.Request.Context())
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, gin.H{"total": total, "by_platform": byPlatform})
}

func (h *Handler) AdminStats(c *gin.Context) {
	st, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, st)
}

func (h *Handler) AdminUserStatus(c *gin.Context) {
	uid := strings.TrimSpace(c.Param("id"))
	if uid == "" {
		fail(c, http.StatusBadRequest, "用户 ID 不合法")
		return
	}
	list, err := h.svc.MyDevices(c.Request.Context(), uid)
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "在线服务暂不可用")
		return
	}
	ok200(c, gin.H{"user_id": uid, "online": len(list) > 0, "devices": list})
}

func (h *Handler) AdminKick(c *gin.Context) {
	uid := strings.TrimSpace(c.Param("id"))
	if uid == "" {
		fail(c, http.StatusBadRequest, "用户 ID 不合法")
		return
	}
	deviceID := c.Param("device")
	if deviceID == "" {
		fail(c, http.StatusBadRequest, "device 不能为空")
		return
	}
	if err := h.svc.Offline(c.Request.Context(), uid, deviceID); err != nil {
		fail(c, http.StatusServiceUnavailable, "下线失败")
		return
	}
	ok200(c, gin.H{"user_id": uid, "device_id": deviceID, "kicked": true})
}

func (h *Handler) AdminCleanup(c *gin.Context) {
	n, err := h.svc.RunCleanup(c.Request.Context())
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "清理失败")
		return
	}
	ok200(c, gin.H{"removed": n})
}

func defaultUIDFunc(c *gin.Context) (string, bool) {
	v, exists := c.Get("uid")
	if !exists {
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	return s, s != ""
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

func ok200(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": data})
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"code": status, "message": msg})
}
