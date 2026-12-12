package points

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/testdb"
)

func TestPointsReturnAndLedgerAgree(t *testing.T) {
	s := New(testdb.Open(t, &model.PointsTransaction{}, &model.PointsAccount{}))
	ctx := t.Context()
	require.NoError(t, s.db.Create(&model.PointsAccount{UserID: "u", Balance: 100}).Error)
	require.NoError(t, s.db.Transaction(func(tx *gorm.DB) error {
		balance, err := s.Spend(ctx, tx, "u", 20, model.PointsRefOrder, "order", "")
		require.NoError(t, err)
		require.EqualValues(t, 80, balance)
		balance, err = s.Refund(ctx, tx, "u", 20, model.PointsRefOrder, "order", "")
		require.NoError(t, err)
		require.EqualValues(t, 100, balance)
		var ledger model.PointsTransaction
		require.NoError(t, tx.Last(&ledger).Error)
		require.Equal(t, balance, ledger.BalanceAfter)
		var account model.PointsAccount
		require.NoError(t, tx.First(&account).Error)
		require.Equal(t, balance, account.Balance)
		return nil
	}))
}
