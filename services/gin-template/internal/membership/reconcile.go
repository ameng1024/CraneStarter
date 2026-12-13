package membership

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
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

const maxBillSize = 8 << 20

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
	if len(data) > maxBillSize {
		return nil, fmt.Errorf("%w: 文件超过 8 MiB", ErrBillParse)
	}
	raw, err := decodeBill(data)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1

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
		for i := range record {
			record[i] = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(record[i]), "`"))
		}
		if headerIdx < 0 {
			colOrder, colAmount, colTrade, colStatus = -1, -1, -1, -1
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
		if len(record) == 0 {
			continue
		}
		if strings.HasPrefix(record[0], "总交易单数") {
			// 同行汇总或微信导出的双行表尾。
			counts := record[1:]
			if len(counts) == 0 || strings.Contains(counts[0], "金额") {
				counts, err = reader.Read()
				if err != nil {
					return nil, fmt.Errorf("%w: 缺少汇总值", ErrBillParse)
				}
				for i := range counts {
					counts[i] = strings.Trim(strings.TrimSpace(counts[i]), "`")
				}
			}
			if len(counts) == 0 || counts[0] != strconv.Itoa(len(rows)) {
				return nil, fmt.Errorf("%w: 第 %d 行汇总笔数不符", ErrBillParse, line+1)
			}
			if len(counts) > 1 && counts[1] != "" {
				expected, err := parseYuanToCents(counts[1])
				var sum int64
				for _, row := range rows {
					sum += row.Amount
				}
				if err != nil || expected != sum {
					return nil, fmt.Errorf("%w: 汇总金额不符", ErrBillParse)
				}
			}
			if _, err := reader.Read(); !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("%w: 汇总后仍有数据", ErrBillParse)
			}
			break
		}
		if strings.HasPrefix(record[0], "#") {
			continue
		}
		if len(record) <= max(colOrder, colAmount, colTrade, colStatus) || record[colOrder] == "" {
			return nil, fmt.Errorf("%w: 第 %d 行缺少字段", ErrBillParse, line+1)
		}
		orderNo := record[colOrder]
		amount, err := parseYuanToCents(record[colAmount])
		if err != nil {
			return nil, fmt.Errorf("%w: 第 %d 行金额无效", ErrBillParse, line+1)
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
		if len(parts[1]) == 0 || len(parts[1]) > 2 || strings.ContainsAny(parts[1], "+-") {
			return 0, ErrBillParse
		}
		frac := (parts[1] + "00")[:2]
		cents, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, err
		}
	}
	if yuan < 0 || yuan > (math.MaxInt64-cents)/100 {
		return 0, ErrBillParse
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
	switch s {
	case "REFUND", "REFUNDED", "REFUND_SUCCESS", "退款", "退款成功", "已退款", "已全额退款":
		return billStatusRefunded
	case "SUCCESS", "TRADE_SUCCESS", "TRADE_FINISHED", "成功", "交易成功", "支付成功", "已收款":
		return billStatusSuccess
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
	billDate, err := time.ParseInLocation("2006-01-02", in.BillDate, shanghai)
	if err != nil {
		return nil, fmt.Errorf("%w: 账单日期格式应为 YYYY-MM-DD", ErrInvalidParam)
	}
	// 之后只用校验过的规范值，不再引用请求里的原始字符串。
	channel, dayKey := model.ChannelWechat, billDate.Format("2006-01-02")
	if in.Channel == model.ChannelAlipay {
		channel = model.ChannelAlipay
	}
	rows, err := ParseBill(in.Content)
	if err != nil {
		return nil, err
	}

	var batch *model.ReconcileBatch
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 旧批次只做归档。事务锁也覆盖该日首次同时导入的情况。
		// 锁名在 SQL 内拼接，渠道与日期各自走参数绑定。
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('bill:' || ? || ':' || ?))", channel, dayKey).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&model.ReconcileBatch{}).Where("channel = ? AND bill_date = ? AND archived_at IS NULL", channel, dayKey).Update("archived_at", time.Now()).Error; err != nil {
			return err
		}

		batch = &model.ReconcileBatch{
			BatchNo:   newBatchNo(),
			Channel:   channel,
			BillDate:  dayKey,
			FileName:  in.FileName,
			CreatedBy: in.OperatorID,
		}

		// 本地同期订单：账单日当天该渠道支付成功的单子
		dayEnd := billDate.Add(24 * time.Hour)
		var locals []model.MembershipOrder
		if err := tx.Where("channel = ? AND paid_at >= ? AND paid_at < ?", channel, billDate, dayEnd).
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
		matchedOrders := make(map[uint64]bool, len(locals))
		matchedEvents := make(map[string]bool, len(rows))
		var totalAmount int64
		for _, row := range rows {
			eventKey := row.OrderNo + "|" + row.TradeNo + "|" + normalizeBillStatus(row.Status)
			if seen[eventKey] {
				return fmt.Errorf("%w: 重复明细 %s，请核对后重新导入", ErrBillParse, row.OrderNo)
			}
			seen[eventKey] = true
			if (row.Amount > 0 && totalAmount > math.MaxInt64-row.Amount) || (row.Amount < 0 && totalAmount < math.MinInt64-row.Amount) {
				return ErrBillParse
			}
			totalAmount += row.Amount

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
			matchedKey := fmt.Sprintf("%d:%s", order.ID, billStatus)
			if matchedEvents[matchedKey] {
				return fmt.Errorf("%w: 多行匹配同一笔交易 %s", ErrBillParse, order.OrderNo)
			}
			matchedEvents[matchedKey] = true
			matchedOrders[order.ID] = true
			item.OrderID = &order.ID
			item.OrderNo = order.OrderNo
			item.LocalAmount = order.Amount
			item.LocalStatus = order.Status

			switch {
			case billStatus == billStatusOther:
				item.DiffType = model.ReconcileStatusMismatch
				item.Note = "账单状态未识别或交易未完成，需人工核对"
			case order.ChannelTradeNo != "" && row.TradeNo != "" && order.ChannelTradeNo != row.TradeNo:
				item.DiffType = model.ReconcileStatusMismatch
				item.Note = "交易号不一致"
			case order.Amount != row.Amount:
				item.DiffType = model.ReconcileAmountMismatch
				item.Note = fmt.Sprintf("金额不一致：账单 %d 分，本地 %d 分", row.Amount, order.Amount)
			case billStatus == billStatusRefunded && order.Status != model.OrderStatusRefunded:
				item.DiffType = model.ReconcileStatusMismatch
				item.Note = "账单标为退款，本地尚未全额退款，请核对退款流水"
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
			if matchedOrders[order.ID] {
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
		var matchedAmount int64
		for _, item := range items {
			if item.DiffType == model.ReconcileMatched {
				matched++
				if item.BillAmount > 0 && matchedAmount > math.MaxInt64-item.BillAmount {
					return ErrBillParse
				}
				matchedAmount += item.BillAmount
			}
		}
		batch.TotalCount = len(rows)
		batch.TotalAmount = totalAmount
		batch.MatchedCount = matched
		batch.MatchedAmount = &matchedAmount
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
	query := s.db.WithContext(ctx).Model(&model.ReconcileBatch{}).Where("archived_at IS NULL")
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
