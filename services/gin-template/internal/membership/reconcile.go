package membership

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// 对账错误
var (
	ErrBillEmpty    = errors.New("账单文件为空或没有可识别的明细")
	ErrBillParse    = errors.New("账单解析失败")
	ErrBatchNotMade = errors.New("对账批次不存在")
)

// BillRow 渠道账单中的一行
type BillRow struct {
	OrderNo string
	TradeNo string
	Amount  int64 // 分
	Status  string
}

// 账单状态归一
const (
	billStatusSuccess  = "success"
	billStatusRefunded = "refunded"
	billStatusOther    = "other"
)

// decodeBill 解码账单：微信/支付宝导出的 CSV 常见 GBK，先尝试 UTF-8。
func decodeBill(data []byte) ([]byte, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(data) {
		return data, nil
	}
	decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data)
	if err != nil {
		return nil, fmt.Errorf("%w: 文件编码无法识别，请导出 UTF-8 或 GBK 编码的 CSV", ErrBillParse)
	}
	return decoded, nil
}

// shanghai 对账按北京时间切日
var shanghai = time.FixedZone("CST", 8*3600)

// ParseBill 解析微信/支付宝对账单 CSV。
// 兼容：微信账单开头的说明行、金额带 ¥ 或千分位、状态中英文。
func ParseBill(data []byte) ([]BillRow, error) {
	raw, err := decodeBill(data)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	var (
		headerIdx = -1
		colOrder  = -1
		colTrade  = -1
		colAmount = -1
		colStatus = -1
		rows      []BillRow
	)

	for line := 0; ; line++ {
		record, err := reader.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("%w: 第 %d 行解析失败", ErrBillParse, line+1)
		}
		if headerIdx < 0 {
			for i, cell := range record {
				cell = strings.TrimSpace(cell)
				switch {
				case colOrder < 0 && (strings.Contains(cell, "商户订单号") || strings.Contains(cell, "商户单号")):
					colOrder = i
				case colTrade < 0 && (strings.Contains(cell, "微信订单号") || strings.Contains(cell, "支付宝交易号") || strings.Contains(cell, "交易号") || strings.Contains(cell, "渠道订单号")):
					colTrade = i
				case colAmount < 0 && (strings.Contains(cell, "订单金额") || strings.Contains(cell, "金额")):
					colAmount = i
				case colStatus < 0 && (strings.Contains(cell, "交易状态") || strings.Contains(cell, "状态")):
					colStatus = i
				}
			}
			if colOrder >= 0 && colAmount >= 0 {
				headerIdx = line
			}
			continue
		}
		if len(record) <= colOrder || len(record) <= colAmount {
			continue
		}
		orderNo := strings.TrimSpace(record[colOrder])
		if orderNo == "" || strings.HasPrefix(orderNo, "总交易单数") || strings.HasPrefix(orderNo, "#") {
			continue
		}
		amount, err := parseYuanToCents(record[colAmount])
		if err != nil {
			continue
		}
		row := BillRow{OrderNo: orderNo, Amount: amount}
		if colTrade >= 0 && len(record) > colTrade {
			row.TradeNo = strings.TrimSpace(record[colTrade])
		}
		if colStatus >= 0 && len(record) > colStatus {
			row.Status = strings.TrimSpace(record[colStatus])
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, ErrBillEmpty
	}
	return rows, nil
}

// parseYuanToCents 金额字符串转分，支持 "¥1,299.00" / "12.3" / "0.00"。
func parseYuanToCents(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	s = strings.NewReplacer("¥", "", "￥", "", ",", "", "元", "", " ", "").Replace(s)
	if s == "" || s == "-" {
		return 0, fmt.Errorf("empty amount")
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	parts := strings.SplitN(s, ".", 2)
	yuan, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	var cents int64
	if len(parts) == 2 {
		frac := (parts[1] + "00")[:2]
		cents, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, err
		}
	}
	total := yuan*100 + cents
	if neg {
		total = -total
	}
	return total, nil
}

// normalizeBillStatus 归一账单状态
func normalizeBillStatus(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	switch {
	case s == "":
		return billStatusSuccess
	case strings.Contains(s, "REFUND") || strings.Contains(raw, "退款"):
		return billStatusRefunded
	case strings.Contains(s, "SUCCESS") || strings.Contains(raw, "成功") || strings.Contains(raw, "已收"):
		return billStatusSuccess
	case strings.Contains(s, "CLOSED") || strings.Contains(raw, "关闭") || strings.Contains(raw, "失败"):
		return billStatusOther
	default:
		return billStatusOther
	}
}

// ImportBillInput 导入对账单
type ImportBillInput struct {
	Channel    string
	BillDate   string // YYYY-MM-DD
	FileName   string
	Content    []byte
	OperatorID string
}

// ImportBill 导入账单并与本地订单比对，生成差异明细。
func (s *Service) ImportBill(ctx context.Context, in ImportBillInput) (*model.ReconcileBatch, error) {
	if in.Channel != model.ChannelWechat && in.Channel != model.ChannelAlipay {
		return nil, fmt.Errorf("%w: 目前支持微信与支付宝账单", ErrInvalidParam)
	}
	if _, err := time.Parse("2006-01-02", in.BillDate); err != nil {
		return nil, fmt.Errorf("%w: 账单日期格式应为 YYYY-MM-DD", ErrInvalidParam)
	}
	rows, err := ParseBill(in.Content)
	if err != nil {
		return nil, err
	}

	var batch *model.ReconcileBatch
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 同一渠道同一天只保留一份账单，重复导入先清掉旧的明细
		var old model.ReconcileBatch
		if err := tx.Where("channel = ? AND bill_date = ?", in.Channel, in.BillDate).First(&old).Error; err == nil {
			if err := tx.Where("batch_id = ?", old.ID).Delete(&model.ReconcileItem{}).Error; err != nil {
				return err
			}
			if err := tx.Delete(&old).Error; err != nil {
				return err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		batch = &model.ReconcileBatch{
			BatchNo:   newBatchNo(),
			Channel:   in.Channel,
			BillDate:  in.BillDate,
			FileName:  in.FileName,
			CreatedBy: in.OperatorID,
		}

		// 本地同期订单：账单日当天该渠道支付成功的单子
		dayStart, _ := time.ParseInLocation("2006-01-02", in.BillDate, shanghai)
		dayEnd := dayStart.Add(24 * time.Hour)
		var locals []model.MembershipOrder
		if err := tx.Where("channel = ? AND paid_at >= ? AND paid_at < ?", in.Channel, dayStart, dayEnd).
			Find(&locals).Error; err != nil {
			return err
		}
		localByNo := make(map[string]*model.MembershipOrder, len(locals))
		localByTrade := make(map[string]*model.MembershipOrder, len(locals))
		for i := range locals {
			order := &locals[i]
			localByNo[order.OrderNo] = order
			if order.ChannelTradeNo != "" {
				localByTrade[order.ChannelTradeNo] = order
			}
		}

		items := make([]model.ReconcileItem, 0, len(rows))
		seen := make(map[string]bool, len(rows))
		var totalAmount int64
		for _, row := range rows {
			totalAmount += row.Amount
			if seen[row.OrderNo] {
				continue
			}
			seen[row.OrderNo] = true

			order := localByNo[row.OrderNo]
			if order == nil && row.TradeNo != "" {
				order = localByTrade[row.TradeNo]
			}
			billStatus := normalizeBillStatus(row.Status)

			item := model.ReconcileItem{
				BillOrderNo: row.OrderNo,
				BillTradeNo: row.TradeNo,
				BillAmount:  row.Amount,
				BillStatus:  row.Status,
				OrderNo:     row.OrderNo,
			}
			if order == nil {
				item.DiffType = model.ReconcileMissingLocal
				item.Note = "账单有、本地无：可能漏发权益，建议按订单号人工补单"
				items = append(items, item)
				continue
			}
			item.OrderID = &order.ID
			item.OrderNo = order.OrderNo
			item.LocalAmount = order.Amount
			item.LocalStatus = order.Status

			switch {
			case order.Amount != row.Amount:
				item.DiffType = model.ReconcileAmountMismatch
				item.Note = fmt.Sprintf("金额不一致：账单 %d 分，本地 %d 分", row.Amount, order.Amount)
			case billStatus == billStatusRefunded && order.Status != model.OrderStatusRefunded && order.RefundedAmount == 0:
				item.DiffType = model.ReconcileStatusMismatch
				item.Note = "账单已退款、本地未退款：请在退款管理中补录"
			case billStatus == billStatusSuccess && order.Status != model.OrderStatusPaid && order.Status != model.OrderStatusPartiallyRefunded:
				item.DiffType = model.ReconcileStatusMismatch
				item.Note = fmt.Sprintf("账单支付成功、本地状态为 %s", order.Status)
			default:
				item.DiffType = model.ReconcileMatched
				item.Note = ""
			}
			items = append(items, item)
		}

		// 本地有、账单无
		for _, order := range locals {
			if seen[order.OrderNo] {
				continue
			}
			if order.ChannelTradeNo == "" {
				continue // 还没拿到渠道单号，属于未完成支付
			}
			items = append(items, model.ReconcileItem{
				DiffType:    model.ReconcileMissingBill,
				OrderID:     &order.ID,
				OrderNo:     order.OrderNo,
				LocalAmount: order.Amount,
				LocalStatus: order.Status,
				Note:        "本地已支付、账单无此单：多为测试单或渠道未结算",
			})
		}

		matched := 0
		for _, item := range items {
			if item.DiffType == model.ReconcileMatched {
				matched++
			}
		}
		batch.TotalCount = len(rows)
		batch.TotalAmount = totalAmount
		batch.MatchedCount = matched
		batch.DiffCount = len(items) - matched
		if err := tx.Create(batch).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].BatchID = batch.ID
		}
		if len(items) > 0 {
			if err := tx.CreateInBatches(items, 200).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return batch, nil
}

// ListBatches 对账批次列表
func (s *Service) ListBatches(ctx context.Context, channel string, offset, limit int) ([]model.ReconcileBatch, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.ReconcileBatch{})
	if channel != "" {
		query = query.Where("channel = ?", channel)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.ReconcileBatch
	err := query.Order("id DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// BatchDetail 对账批次 + 明细
type BatchDetail struct {
	Batch *model.ReconcileBatch `json:"batch"`
	Items []model.ReconcileItem `json:"items"`
}

// GetBatch 对账明细
func (s *Service) GetBatch(ctx context.Context, id uint64, diffOnly bool) (*BatchDetail, error) {
	var batch model.ReconcileBatch
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&batch).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBatchNotMade
		}
		return nil, err
	}
	query := s.db.WithContext(ctx).Where("batch_id = ?", id)
	if diffOnly {
		query = query.Where("diff_type <> ?", model.ReconcileMatched)
	}
	var items []model.ReconcileItem
	if err := query.Order("diff_type, id").Find(&items).Error; err != nil {
		return nil, err
	}
	return &BatchDetail{Batch: &batch, Items: items}, nil
}

// DeleteBatch 删除对账批次
func (s *Service) DeleteBatch(ctx context.Context, id uint64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("batch_id = ?", id).Delete(&model.ReconcileItem{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.ReconcileBatch{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrBatchNotMade
		}
		return nil
	})
}

func newBatchNo() string {
	return "RC" + time.Now().Format("20060102150405") + randomDigits(4)
}
