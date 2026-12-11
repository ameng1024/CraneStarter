// Package points 虚拟积分系统：积分账户、流水、规则，以及积分支付与退款。
package points

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

var (
	// ErrInsufficient 余额不足
	ErrInsufficient = errors.New("积分不足")
	// ErrDisabled 积分系统未启用
	ErrDisabled = errors.New("积分系统未启用")
	// ErrInvalidPoints 积分数不合法
	ErrInvalidPoints = errors.New("积分数不合法")
	// ErrAccountNotFound 积分账户不存在
	ErrAccountNotFound = errors.New("积分账户不存在")
)

// Service 积分服务。写操作都接收外部事务，便于和下单/退款保持同一事务。
type Service struct {
	db *gorm.DB
}

// New 创建积分服务
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// DefaultRule 默认规则：1 元返 1 积分，100 积分抵 1 元。
var DefaultRule = model.PointsRule{
	ID:            1,
	Enabled:       true,
	EarnPerYuan:   1,
	RedeemPerYuan: 100,
	MinRedeem:     0,
}

// Rule 读取积分规则，不存在时初始化默认规则。
func (s *Service) Rule(ctx context.Context) (*model.PointsRule, error) {
	var rule model.PointsRule
	err := s.db.WithContext(ctx).Order("id").First(&rule).Error
	if err == nil {
		return &rule, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	rule = DefaultRule
	if err := s.db.WithContext(ctx).Create(&rule).Error; err != nil {
		// 并发初始化时忽略唯一冲突，重新读一次
		if err2 := s.db.WithContext(ctx).Order("id").First(&rule).Error; err2 != nil {
			return nil, err
		}
	}
	return &rule, nil
}

// UpdateRule 更新积分规则
func (s *Service) UpdateRule(ctx context.Context, enabled bool, earnPerYuan, redeemPerYuan, minRedeem int64) (*model.PointsRule, error) {
	if earnPerYuan < 0 || redeemPerYuan <= 0 || minRedeem < 0 {
		return nil, ErrInvalidPoints
	}
	rule, err := s.Rule(ctx)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"enabled":         enabled,
		"earn_per_yuan":   earnPerYuan,
		"redeem_per_yuan": redeemPerYuan,
		"min_redeem":      minRedeem,
	}
	if err := s.db.WithContext(ctx).Model(rule).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.Rule(ctx)
}

// AccountView 积分账户 + 用户信息
type AccountView struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	Nickname    string    `json:"nickname"`
	Balance     int64     `json:"balance"`
	TotalEarned int64     `json:"total_earned"`
	TotalSpent  int64     `json:"total_spent"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GetAccount 查询账户，不存在时返回零余额视图（不建行，避免读接口写库）。
func (s *Service) GetAccount(ctx context.Context, userID string) (*AccountView, error) {
	var account model.PointsAccount
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&account).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		account = model.PointsAccount{UserID: userID}
	}
	view := &AccountView{
		UserID:      userID,
		Balance:     account.Balance,
		TotalEarned: account.TotalEarned,
		TotalSpent:  account.TotalSpent,
		UpdatedAt:   account.UpdatedAt,
	}
	var user model.User
	if err := s.db.WithContext(ctx).Select("username", "nickname").Where("id = ?", userID).First(&user).Error; err == nil {
		view.Username = user.Username
		view.Nickname = user.Nickname
	}
	return view, nil
}

// TxFilter 积分流水筛选
type TxFilter struct {
	UserID  string
	Type    string
	Keyword string
}

// ListTransactions 积分流水列表
func (s *Service) ListTransactions(ctx context.Context, filter TxFilter, page, size int) ([]model.PointsTransaction, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.PointsTransaction{})
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("remark ILIKE ? OR ref_id ILIKE ?", like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.PointsTransaction
	err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, total, err
}

// ListAccounts 后台积分账户列表（带用户名）
func (s *Service) ListAccounts(ctx context.Context, keyword string, page, size int) ([]AccountView, int64, error) {
	query := s.db.WithContext(ctx).Table("points_accounts AS p")
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Joins("LEFT JOIN users u ON u.id = p.user_id").
			Where("u.username ILIKE ? OR u.nickname ILIKE ? OR p.user_id = ?", like, like, keyword)
	} else {
		query = query.Joins("LEFT JOIN users u ON u.id = p.user_id")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []struct {
		UserID      string
		Username    string
		Nickname    string
		Balance     int64
		TotalEarned int64
		TotalSpent  int64
		UpdatedAt   time.Time
	}
	err := query.Select("p.user_id, COALESCE(u.username,'') AS username, COALESCE(u.nickname,'') AS nickname, p.balance, p.total_earned, p.total_spent, p.updated_at").
		Order("p.updated_at DESC").Offset((page - 1) * size).Limit(size).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	list := make([]AccountView, 0, len(rows))
	for _, row := range rows {
		list = append(list, AccountView{
			UserID: row.UserID, Username: row.Username, Nickname: row.Nickname,
			Balance: row.Balance, TotalEarned: row.TotalEarned, TotalSpent: row.TotalSpent, UpdatedAt: row.UpdatedAt,
		})
	}
	return list, total, nil
}

// accountForUpdate 在事务内锁定账户，不存在则创建。
func accountForUpdate(tx *gorm.DB, userID string) (*model.PointsAccount, error) {
	var account model.PointsAccount
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&account).Error
	if err == nil {
		return &account, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	account = model.PointsAccount{UserID: userID}
	if err := tx.Create(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// writeTx 记流水并更新账户余额，change 为正表示增加。
func writeTx(tx *gorm.DB, account *model.PointsAccount, txType string, change int64, refType, refID, remark, operatorID string) error {
	next := account.Balance + change
	if next < 0 {
		return ErrInsufficient
	}
	// 幂等：同一业务单据同一类型只记一次
	var count int64
	if refID != "" {
		if err := tx.Model(&model.PointsTransaction{}).
			Where("user_id = ? AND type = ? AND ref_type = ? AND ref_id = ?", account.UserID, txType, refType, refID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
	}
	updates := map[string]any{
		"balance": next,
		"version": gorm.Expr("version + 1"),
	}
	if change > 0 {
		updates["total_earned"] = gorm.Expr("total_earned + ?", change)
	} else {
		updates["total_spent"] = gorm.Expr("total_spent + ?", -change)
	}
	if err := tx.Model(account).Updates(updates).Error; err != nil {
		return err
	}
	account.Balance = next
	return tx.Create(&model.PointsTransaction{
		UserID:       account.UserID,
		Type:         txType,
		Change:       change,
		BalanceAfter: next,
		RefType:      refType,
		RefID:        refID,
		Remark:       remark,
		OperatorID:   operatorID,
	}).Error
}

// Spend 积分支付扣减。tx 必须是调用方的事务，保证扣积分与发放权益同生共死。
func (s *Service) Spend(ctx context.Context, tx *gorm.DB, userID string, amount int64, refType, refID, remark string) (int64, error) {
	if amount <= 0 {
		return 0, ErrInvalidPoints
	}
	account, err := accountForUpdate(tx.WithContext(ctx), userID)
	if err != nil {
		return 0, err
	}
	if account.Balance < amount {
		return account.Balance, ErrInsufficient
	}
	if err := writeTx(tx.WithContext(ctx), account, model.PointsTypeSpend, -amount, refType, refID, remark, ""); err != nil {
		return account.Balance, err
	}
	return account.Balance - amount, nil
}

// Refund 退款退回积分
func (s *Service) Refund(ctx context.Context, tx *gorm.DB, userID string, amount int64, refType, refID, remark string) (int64, error) {
	if amount <= 0 {
		return 0, ErrInvalidPoints
	}
	account, err := accountForUpdate(tx.WithContext(ctx), userID)
	if err != nil {
		return 0, err
	}
	if err := writeTx(tx.WithContext(ctx), account, model.PointsTypeRefund, amount, refType, refID, remark, ""); err != nil {
		return account.Balance, err
	}
	return account.Balance + amount, nil
}

// EarnForOrder 订单支付成功返积分，按规则计算，幂等。
func (s *Service) EarnForOrder(ctx context.Context, tx *gorm.DB, userID, orderNo string, amountCents int64) (int64, error) {
	rule, err := s.Rule(ctx)
	if err != nil {
		return 0, err
	}
	if !rule.Enabled || rule.EarnPerYuan <= 0 || amountCents <= 0 {
		return 0, nil
	}
	earned := computeEarnPoints(amountCents, rule.EarnPerYuan)
	if earned <= 0 {
		return 0, nil
	}
	account, err := accountForUpdate(tx.WithContext(ctx), userID)
	if err != nil {
		return 0, err
	}
	remark := fmt.Sprintf("订单 %s 消费返积分", orderNo)
	if err := writeTx(tx.WithContext(ctx), account, model.PointsTypeEarn, earned, model.PointsRefOrder, orderNo, remark, ""); err != nil {
		return 0, err
	}
	return earned, nil
}

// computeEarnPoints 按金额（分）与比例计算返积分，不足 1 元的部分不计。
func computeEarnPoints(amountCents, earnPerYuan int64) int64 {
	if amountCents <= 0 || earnPerYuan <= 0 {
		return 0
	}
	return amountCents / 100 * earnPerYuan
}

// ClawbackForOrder 全额退款时回收该订单返过的积分，最多扣到 0。
func (s *Service) ClawbackForOrder(ctx context.Context, tx *gorm.DB, userID, orderNo string) (int64, error) {
	var earned model.PointsTransaction
	err := tx.WithContext(ctx).
		Where("user_id = ? AND type = ? AND ref_type = ? AND ref_id = ?", userID, model.PointsTypeEarn, model.PointsRefOrder, orderNo).
		First(&earned).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, err
	}
	if earned.Change <= 0 {
		return 0, nil
	}
	account, err := accountForUpdate(tx.WithContext(ctx), userID)
	if err != nil {
		return 0, err
	}
	back := earned.Change
	if back > account.Balance {
		back = account.Balance
	}
	if back == 0 {
		return 0, nil
	}
	remark := fmt.Sprintf("订单 %s 退款回收返积分", orderNo)
	if err := writeTx(tx.WithContext(ctx), account, model.PointsTypeAdjust, -back, model.PointsRefOrder, "clawback:"+orderNo, remark, ""); err != nil {
		return 0, err
	}
	return back, nil
}

// Adjust 人工调整积分（正数增加、负数扣减）
func (s *Service) Adjust(ctx context.Context, userID string, change int64, reason, operatorID string) (*AccountView, error) {
	if change == 0 {
		return nil, ErrInvalidPoints
	}
	if reason == "" {
		return nil, errors.New("请填写调整原因")
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		account, err := accountForUpdate(tx, userID)
		if err != nil {
			return err
		}
		if account.Balance+change < 0 {
			return ErrInsufficient
		}
		refID := uuid.NewString()
		return writeTx(tx, account, model.PointsTypeAdjust, change, model.PointsRefManual, refID, reason, operatorID)
	})
	if err != nil {
		return nil, err
	}
	return s.GetAccount(ctx, userID)
}
