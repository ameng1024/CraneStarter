package membership

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// alipayPay 支付宝适配：电脑网站支付下单 + 异步通知验签。
type alipayPay struct {
	client *alipay.Client
	cfg    config.AlipayPayConfig
}

func newAlipayPay(cfg config.AlipayPayConfig) (*alipayPay, error) {
	if cfg.AppID == "" || cfg.PrivateKey == "" || cfg.PublicKey == "" {
		return nil, ErrPaymentNotConfigured
	}
	client, err := alipay.NewClient(cfg.AppID, cfg.PrivateKey, cfg.IsProd)
	if err != nil {
		return nil, fmt.Errorf("初始化支付宝客户端失败: %w", err)
	}
	client.SetCharset(alipay.UTF8).
		SetSignType(alipay.RSA2).
		SetNotifyUrl(cfg.NotifyURL)
	if cfg.ReturnURL != "" {
		client.SetReturnUrl(cfg.ReturnURL)
	}
	return &alipayPay{client: client, cfg: cfg}, nil
}

// createPagePay 生成电脑网站支付跳转链接
func (a *alipayPay) createPagePay(ctx context.Context, orderNo string, amount int64, title string) (string, error) {
	if a.cfg.NotifyURL == "" {
		return "", fmt.Errorf("%w: 缺少支付宝回调地址", ErrPaymentNotConfigured)
	}
	bm := make(gopay.BodyMap)
	bm.Set("subject", truncateRunes(title, 120)).
		Set("out_trade_no", orderNo).
		Set("total_amount", formatCents(amount)).
		Set("product_code", "FAST_INSTANT_TRADE_PAY")

	payURL, err := a.client.TradePagePay(ctx, bm)
	if err != nil {
		return "", fmt.Errorf("支付宝下单失败: %w", err)
	}
	if payURL == "" {
		return "", fmt.Errorf("支付宝下单未返回支付链接")
	}
	return payURL, nil
}

// HandleAlipayNotify 处理支付宝异步通知：验签 → 校验应用与金额 → 事务内发放权益。
func (s *Service) HandleAlipayNotify(ctx context.Context, req *http.Request) error {
	if s.alipay == nil {
		return ErrPaymentNotConfigured
	}

	bm, err := alipay.ParseNotifyToBodyMap(req)
	if err != nil {
		return fmt.Errorf("%w: 解析通知失败", ErrInvalidSignature)
	}

	// VerifySign 会删除 sign / sign_type，先复制一份用于验签
	verifyMap := make(gopay.BodyMap, len(bm))
	for k, v := range bm {
		verifyMap.Set(k, v)
	}
	ok, err := alipay.VerifySign(s.alipay.cfg.PublicKey, verifyMap)
	if err != nil || !ok {
		return fmt.Errorf("%w: 支付宝验签失败", ErrInvalidSignature)
	}

	if appID := bm.GetString("app_id"); appID != s.alipay.cfg.AppID {
		return fmt.Errorf("%w: 应用 ID 不匹配", ErrInvalidSignature)
	}

	tradeStatus := bm.GetString("trade_status")
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		s.logger.Info("支付宝交易非成功状态", "order_no", bm.GetString("out_trade_no"), "state", tradeStatus)
		return nil
	}

	amount, err := parseCents(bm.GetString("total_amount"))
	if err != nil {
		return fmt.Errorf("%w: 金额格式异常", ErrInvalidSignature)
	}

	raw := model.JSONMap{
		"out_trade_no": bm.GetString("out_trade_no"),
		"trade_no":     bm.GetString("trade_no"),
		"trade_status": tradeStatus,
		"total_amount": bm.GetString("total_amount"),
		"app_id":       bm.GetString("app_id"),
		"gmt_payment":  bm.GetString("gmt_payment"),
	}

	_, err = s.MarkPaidAndGrant(ctx, paidInput{
		OrderNo: bm.GetString("out_trade_no"),
		Channel: model.ChannelAlipay,
		TradeNo: bm.GetString("trade_no"),
		Amount:  amount,
		Raw:     raw,
	})
	return err
}

// formatCents 分 → 元，保留两位小数
func formatCents(cents int64) string {
	return strconv.FormatFloat(float64(cents)/100, 'f', 2, 64)
}

// parseCents 元 → 分，四舍五入到分
func parseCents(yuan string) (int64, error) {
	yuan = strings.TrimSpace(yuan)
	if yuan == "" {
		return 0, fmt.Errorf("empty amount")
	}
	value, err := strconv.ParseFloat(yuan, 64)
	if err != nil {
		return 0, err
	}
	return int64(math.Round(value * 100)), nil
}
