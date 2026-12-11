package points

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

// Register 注册积分接口。user 为登录用户路由，admin 为后台路由。
func (s *Service) Register(user, admin *gin.RouterGroup) {
	user.GET("/account", s.handleAccount)
	user.GET("/transactions", s.handleMyTransactions)

	admin.GET("/accounts", s.handleListAccounts)
	admin.GET("/transactions", s.handleListTransactions)
	admin.POST("/adjust", s.handleAdjust)
	admin.GET("/rule", s.handleGetRule)
	admin.PUT("/rule", s.handleUpdateRule)
}

type adjustRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Change int64  `json:"change" binding:"required"`
	Reason string `json:"reason" binding:"required,max=255"`
}

type ruleRequest struct {
	Enabled       bool  `json:"enabled"`
	EarnPerYuan   int64 `json:"earn_per_yuan"`
	RedeemPerYuan int64 `json:"redeem_per_yuan"`
	MinRedeem     int64 `json:"min_redeem"`
}

func (s *Service) handleAccount(c *gin.Context) {
	userID := c.GetString("userID")
	account, err := s.GetAccount(c.Request.Context(), userID)
	if err != nil {
		s.writeError(c, err)
		return
	}
	rule, err := s.Rule(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{
		"account": account,
		"rule": gin.H{
			"enabled":         rule.Enabled,
			"earn_per_yuan":   rule.EarnPerYuan,
			"redeem_per_yuan": rule.RedeemPerYuan,
			"min_redeem":      rule.MinRedeem,
		},
	})
}

func (s *Service) handleMyTransactions(c *gin.Context) {
	page, size := parsePage(c)
	list, total, err := s.ListTransactions(c.Request.Context(), TxFilter{
		UserID: c.GetString("userID"),
		Type:   c.Query("type"),
	}, page, size)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": list, "total": total, "page": page, "page_size": size})
}

func (s *Service) handleListAccounts(c *gin.Context) {
	page, size := parsePage(c)
	list, total, err := s.ListAccounts(c.Request.Context(), c.Query("keyword"), page, size)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": list, "total": total, "page": page, "page_size": size})
}

func (s *Service) handleListTransactions(c *gin.Context) {
	page, size := parsePage(c)
	list, total, err := s.ListTransactions(c.Request.Context(), TxFilter{
		UserID:  c.Query("user_id"),
		Type:    c.Query("type"),
		Keyword: c.Query("keyword"),
	}, page, size)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, gin.H{"list": list, "total": total, "page": page, "page_size": size})
}

func (s *Service) handleAdjust(c *gin.Context) {
	var req adjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数不合法")
		return
	}
	account, err := s.Adjust(c.Request.Context(), req.UserID, req.Change, req.Reason, c.GetString("userID"))
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, account)
}

func (s *Service) handleGetRule(c *gin.Context) {
	rule, err := s.Rule(c.Request.Context())
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, rule)
}

func (s *Service) handleUpdateRule(c *gin.Context) {
	var req ruleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数不合法")
		return
	}
	rule, err := s.UpdateRule(c.Request.Context(), req.Enabled, req.EarnPerYuan, req.RedeemPerYuan, req.MinRedeem)
	if err != nil {
		s.writeError(c, err)
		return
	}
	response.Success(c, rule)
}

func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	return page, size
}

func (s *Service) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInsufficient):
		response.BadRequest(c, "积分不足")
	case errors.Is(err, ErrInvalidPoints):
		response.BadRequest(c, "积分数不合法")
	case errors.Is(err, ErrAccountNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, ErrDisabled):
		response.BadRequest(c, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "积分操作失败：%s"+err.Error())
	}
}
