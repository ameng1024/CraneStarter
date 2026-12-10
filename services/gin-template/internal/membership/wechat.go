package membership

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/wechat/v3"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// wechatPay 微信支付 V3 适配：Native 下单 + 回调验签解密。
type wechatPay struct {
	client     *wechat.ClientV3
	cfg        config.WechatPayConfig
	privateKey string

	mu         sync.Mutex
	publicKeys map[string]*rsa.PublicKey
	fetchedAt  time.Time
	// payPubKey 非空表示商户启用了「微信支付公钥」模式：回调直接用公钥验签，不再下载平台证书
	payPubKey *rsa.PublicKey
}

func newWechatPay(cfg config.WechatPayConfig) (*wechatPay, error) {
	if cfg.AppID == "" || cfg.MchID == "" || cfg.APIv3Key == "" || cfg.PrivateKeyPath == "" {
		return nil, ErrPaymentNotConfigured
	}
	keyBytes, err := os.ReadFile(cfg.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("读取微信商户私钥失败: %w", err)
	}
	client, err := wechat.NewClientV3(cfg.MchID, cfg.SerialNo, cfg.APIv3Key, string(keyBytes))
	if err != nil {
		return nil, fmt.Errorf("初始化微信支付客户端失败: %w", err)
	}
	var payPub *rsa.PublicKey
	if cfg.PublicKeyID != "" && cfg.PublicKey != "" {
		pub, err := parseWechatPayPublicKey(cfg.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("解析微信支付公钥失败: %w", err)
		}
		payPub = pub
	}
	// 平台证书在这里不预加载，回调时按需拉取并缓存，避免启动依赖外网
	return &wechatPay{client: client, cfg: cfg, privateKey: string(keyBytes), payPubKey: payPub}, nil
}

// createNative 生成 Native 扫码支付二维码链接
func (w *wechatPay) createNative(ctx context.Context, orderNo string, amount int64, title string) (string, error) {
	if w.cfg.NotifyURL == "" {
		return "", fmt.Errorf("%w: 缺少微信回调地址", ErrPaymentNotConfigured)
	}
	bm := make(gopay.BodyMap)
	bm.Set("appid", w.cfg.AppID).
		Set("mchid", w.cfg.MchID).
		Set("description", truncateRunes(title, 120)).
		Set("out_trade_no", orderNo).
		Set("notify_url", w.cfg.NotifyURL)
	bm.SetBodyMap("amount", func(b gopay.BodyMap) {
		b.Set("total", amount)
		b.Set("currency", "CNY")
	})

	rsp, err := w.client.V3TransactionNative(ctx, bm)
	if err != nil {
		return "", fmt.Errorf("微信下单失败: %w", err)
	}
	if rsp.Code != wechat.Success {
		return "", fmt.Errorf("微信下单失败: %s", rsp.Error)
	}
	if rsp.Response == nil || rsp.Response.CodeUrl == "" {
		return "", fmt.Errorf("微信下单未返回二维码链接")
	}
	return rsp.Response.CodeUrl, nil
}

// publicKeyMap 获取并缓存微信平台证书公钥（回调验签用），6 小时刷新一次。
func (w *wechatPay) publicKeyMap(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	// 公钥模式：商户后台申请的是「微信支付公钥」而不是平台证书，
	// 此时下载平台证书会返回 RESOURCE_NOT_EXISTS，必须直接用公钥验签。
	if w.payPubKey != nil {
		return map[string]*rsa.PublicKey{w.cfg.PublicKeyID: w.payPubKey}, nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.publicKeys != nil && time.Since(w.fetchedAt) < 6*time.Hour {
		return w.publicKeys, nil
	}

	rsp, err := wechat.GetPlatformRSACerts(ctx, w.cfg.MchID, w.cfg.APIv3Key, w.cfg.SerialNo, w.privateKey)
	if err != nil {
		return nil, fmt.Errorf("获取微信平台证书失败: %w", err)
	}
	if rsp.Code != wechat.Success {
		return nil, fmt.Errorf("获取微信平台证书失败: %s", rsp.Error)
	}

	keys := make(map[string]*rsa.PublicKey, len(rsp.Certs))
	for _, item := range rsp.Certs {
		if item == nil || item.PublicKey == "" {
			continue
		}
		block, _ := pem.Decode([]byte(item.PublicKey))
		if block == nil {
			continue
		}
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			continue
		}
		if rsaPub, ok := pub.(*rsa.PublicKey); ok {
			keys[item.SerialNo] = rsaPub
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("未获取到可用的微信平台证书")
	}
	w.publicKeys = keys
	w.fetchedAt = time.Now()
	return keys, nil
}

// HandleWechatNotify 处理微信支付结果通知：验签 → 解密 → 校验商户与金额 → 事务内发放权益。
func (s *Service) HandleWechatNotify(ctx context.Context, req *http.Request) error {
	if s.wechat == nil {
		return ErrPaymentNotConfigured
	}

	notifyReq, err := wechat.V3ParseNotify(req)
	if err != nil {
		return fmt.Errorf("%w: 解析通知失败", ErrInvalidSignature)
	}

	keys, err := s.wechat.publicKeyMap(ctx)
	if err != nil {
		return err
	}
	if err := notifyReq.VerifySignByPKMap(keys); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}

	result, err := notifyReq.DecryptPayCipherText(s.wechat.cfg.APIv3Key)
	if err != nil {
		return fmt.Errorf("%w: 解密通知失败", ErrInvalidSignature)
	}

	// 商户号 / AppID 必须与本地配置一致，防止串号
	if result.Mchid != s.wechat.cfg.MchID || result.Appid != s.wechat.cfg.AppID {
		return fmt.Errorf("%w: 商户信息不匹配", ErrInvalidSignature)
	}
	if result.TradeState != "SUCCESS" {
		// 非成功状态直接确认收到，避免微信重复推送
		s.logger.Info("微信支付非成功状态", "order_no", result.OutTradeNo, "state", result.TradeState)
		return nil
	}

	var amount int64
	if result.Amount != nil {
		amount = int64(result.Amount.Total)
	}

	raw := model.JSONMap{
		"out_trade_no":   result.OutTradeNo,
		"transaction_id": result.TransactionId,
		"trade_state":    result.TradeState,
		"success_time":   result.SuccessTime,
		"appid":          result.Appid,
		"mchid":          result.Mchid,
	}
	if result.Amount != nil {
		raw["amount_total"] = int64(result.Amount.Total)
	}

	_, err = s.MarkPaidAndGrant(ctx, paidInput{
		OrderNo: result.OutTradeNo,
		Channel: model.ChannelWechat,
		TradeNo: result.TransactionId,
		Amount:  amount,
		Raw:     raw,
	})
	return err
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

// parseWechatPayPublicKey 兼容三种写法：裸 base64、带 \n 转义的单行 PEM、正常 PEM。
func parseWechatPayPublicKey(raw string) (*rsa.PublicKey, error) {
	key := strings.TrimSpace(strings.ReplaceAll(raw, "\\n", "\n"))
	if !strings.Contains(key, "BEGIN") {
		var b strings.Builder
		b.WriteString("-----BEGIN PUBLIC KEY-----\n")
		for len(key) > 64 {
			b.WriteString(key[:64])
			b.WriteString("\n")
			key = key[64:]
		}
		b.WriteString(key)
		b.WriteString("\n-----END PUBLIC KEY-----\n")
		key = b.String()
	}
	block, _ := pem.Decode([]byte(key))
	if block == nil {
		return nil, errors.New("公钥不是有效的 PEM 格式")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("公钥不是 RSA 类型")
	}
	return rsaPub, nil
}
