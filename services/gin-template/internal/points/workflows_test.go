package points

import (
	"errors"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
	"aurvis.cn/crane-starter/gin-template/internal/testhttp"
)

func pointsFixture(t *testing.T) *Service {
	t.Helper()
	db := testdb.Open(t, &model.User{}, &model.PointsRule{}, &model.PointsAccount{}, &model.PointsTransaction{})
	require.NoError(t, db.Create(&model.User{ID: "u", Username: "reader", Nickname: "小读者"}).Error)
	return New(db)
}

func TestPointsAccountAndRuleAPI(t *testing.T) {
	s := pointsFixture(t)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("userID", "u") })
	s.Register(r.Group("/points"), r.Group("/admin"))
	api := testhttp.API{T: t, Handler: r}
	var first struct {
		Account AccountView
		Rule    model.PointsRule
	}
	api.JSON("GET", "/points/account", nil, &first)
	require.Equal(t, "reader", first.Account.Username)
	require.Zero(t, first.Account.Balance)
	require.True(t, first.Rule.Enabled)
	var count int64
	require.NoError(t, s.db.Model(&model.PointsAccount{}).Count(&count).Error)
	require.Zero(t, count, "reading the account must not create a row")
	api.Reject("PUT", "/admin/rule", ruleRequest{RedeemPerYuan: 0}, 400)
	api.Reject("PUT", "/admin/rule", "bad rule", 400)
	api.JSON("PUT", "/admin/rule", ruleRequest{Enabled: false, EarnPerYuan: 0, RedeemPerYuan: 75, MinRedeem: 10}, nil)
	var rule model.PointsRule
	api.JSON("GET", "/admin/rule", nil, &rule)
	require.False(t, rule.Enabled)
	require.Zero(t, rule.EarnPerYuan)
	require.EqualValues(t, 75, rule.RedeemPerYuan)
	api.Reject("POST", "/admin/adjust", adjustRequest{UserID: "u", Change: 20}, 400)
	var account AccountView
	api.JSON("POST", "/admin/adjust", adjustRequest{UserID: "u", Change: 50, Reason: "活动奖励"}, &account)
	require.EqualValues(t, 50, account.Balance)
	api.Reject("POST", "/admin/adjust", adjustRequest{UserID: "u", Change: -51, Reason: "扣减"}, 400)
	api.JSON("POST", "/admin/adjust", adjustRequest{UserID: "u", Change: -10, Reason: "修正"}, &account)
	require.EqualValues(t, 40, account.Balance)
	require.EqualValues(t, 50, account.TotalEarned)
	require.EqualValues(t, 10, account.TotalSpent)
	var accounts struct {
		List  []AccountView
		Total int
	}
	path := "/admin/accounts"
	if s.db.Dialector.Name() == "postgres" {
		path += "?keyword=READ"
	}
	api.JSON("GET", path, nil, &accounts)
	require.Equal(t, 1, accounts.Total)
	require.Len(t, accounts.List, 1)
	require.Equal(t, "小读者", accounts.List[0].Nickname)
	var ledger struct {
		Page  int
		Size  int `json:"page_size"`
		Total int
		List  []model.PointsTransaction
	}
	api.JSON("GET", "/points/transactions?type=adjust&page=-1&page_size=500", nil, &ledger)
	require.Equal(t, 1, ledger.Page)
	require.Equal(t, 20, ledger.Size)
	require.Equal(t, 2, ledger.Total)
	require.Len(t, ledger.List, 2)
	require.EqualValues(t, 40, ledger.List[0].BalanceAfter)
	require.Equal(t, "修正", ledger.List[0].Remark)
	api.JSON("GET", "/admin/transactions?user_id=u&type=adjust&page=2&page_size=1", nil, &ledger)
	require.Len(t, ledger.List, 1)
	require.EqualValues(t, 50, ledger.List[0].BalanceAfter)
	if s.db.Dialector.Name() == "postgres" {
		api.JSON("GET", "/admin/transactions?keyword=活动", nil, &ledger)
		require.Equal(t, 1, ledger.Total)
	}
}

func TestPointsTransactionRollbackAndRetry(t *testing.T) {
	s := pointsFixture(t)
	ctx := t.Context()
	_, err := s.UpdateRule(ctx, false, 2, 100, 0)
	require.NoError(t, err)
	require.NoError(t, s.db.Transaction(func(tx *gorm.DB) error {
		earned, err := s.EarnForOrder(ctx, tx, "u", "disabled", 999)
		require.Zero(t, earned)
		return err
	}))
	_, err = s.UpdateRule(ctx, true, 2, 100, 0)
	require.NoError(t, err)
	abort := errors.New("cancel checkout")
	err = s.db.Transaction(func(tx *gorm.DB) error {
		earned, err := s.EarnForOrder(ctx, tx, "u", "A", 999)
		require.NoError(t, err)
		require.EqualValues(t, 18, earned)
		return abort
	})
	require.ErrorIs(t, err, abort)
	before, err := s.GetAccount(ctx, "u")
	require.NoError(t, err)
	require.Zero(t, before.Balance)
	for i := 0; i < 2; i++ {
		require.NoError(t, s.db.Transaction(func(tx *gorm.DB) error {
			_, err := s.EarnForOrder(ctx, tx, "u", "A", 999)
			return err
		}))
	}
	require.NoError(t, s.db.Transaction(func(tx *gorm.DB) error {
		_, err := s.Spend(ctx, tx, "u", 0, model.PointsRefOrder, "B", "")
		require.ErrorIs(t, err, ErrInvalidPoints)
		_, err = s.Refund(ctx, tx, "u", -1, model.PointsRefOrder, "B", "")
		require.ErrorIs(t, err, ErrInvalidPoints)
		balance, err := s.Spend(ctx, tx, "u", 19, model.PointsRefOrder, "B", "")
		require.ErrorIs(t, err, ErrInsufficient)
		require.EqualValues(t, 18, balance)
		for i := 0; i < 2; i++ {
			balance, err = s.Spend(ctx, tx, "u", 13, model.PointsRefOrder, "B", "")
			require.NoError(t, err)
			require.EqualValues(t, 5, balance)
		}
		back, err := s.ClawbackForOrder(ctx, tx, "u", "missing")
		require.NoError(t, err)
		require.Zero(t, back)
		back, err = s.ClawbackForOrder(ctx, tx, "u", "A")
		require.NoError(t, err)
		require.EqualValues(t, 5, back, "clawback is capped at the remaining balance")
		return nil
	}))
	ledger, total, err := s.ListTransactions(ctx, TxFilter{UserID: "u"}, 1, 10)
	require.NoError(t, err)
	require.EqualValues(t, 3, total)
	require.Len(t, ledger, 3)
	require.EqualValues(t, 0, ledger[0].BalanceAfter)
	require.EqualValues(t, 5, ledger[1].BalanceAfter)
	require.EqualValues(t, 18, ledger[2].BalanceAfter)
}
