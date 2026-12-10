package membership

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// TestChannelSmoke 真实渠道连通性自检（默认跳过，避免 CI 出网）：
//
//	MEMBERSHIP_SMOKE=1 \
//	PAYMENT_WECHAT_APP_ID=... PAYMENT_WECHAT_MCH_ID=... PAYMENT_WECHAT_SERIAL_NO=... \
//	PAYMENT_WECHAT_API_V3_KEY=... PAYMENT_WECHAT_PRIVATE_KEY_PATH=... \
//	PAYMENT_ALIPAY_APP_ID=... PAYMENT_ALIPAY_PRIVATE_KEY=... PAYMENT_ALIPAY_PUBLIC_KEY=... \
//	APPLE_BUNDLE_ID=... APPLE_ISSUER_ID=... APPLE_KEY_ID=... APPLE_PRIVATE_KEY_PATH=... \
//	go test ./internal/membership -run TestChannelSmoke -v
//
// 会真实创建一笔 1 分微信订单（随后立即关闭）并验证支付宝签名 URL 能被网关接受。
func TestChannelSmoke(t *testing.T) {
	if os.Getenv("MEMBERSHIP_SMOKE") != "1" {
		t.Skip("set MEMBERSHIP_SMOKE=1 to run")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	t.Run("wechat", func(t *testing.T) {
		cfg := config.WechatPayConfig{
			AppID:          os.Getenv("PAYMENT_WECHAT_APP_ID"),
			MchID:          os.Getenv("PAYMENT_WECHAT_MCH_ID"),
			SerialNo:       os.Getenv("PAYMENT_WECHAT_SERIAL_NO"),
			APIv3Key:       os.Getenv("PAYMENT_WECHAT_API_V3_KEY"),
			PrivateKeyPath: os.Getenv("PAYMENT_WECHAT_PRIVATE_KEY_PATH"),
			NotifyURL:      "https://crane.aurvis.com.cn/admin/api/v1/membership/callbacks/wechat",
		}
		w, err := newWechatPay(cfg)
		if err != nil {
			t.Fatalf("初始化微信客户端失败: %v", err)
		}
		orderNo := fmt.Sprintf("SMOKEWX%d", time.Now().UnixNano()%1e12)
		codeURL, err := w.createNative(ctx, orderNo, 1, "CraneStarter 渠道自检")
		if err != nil {
			t.Fatalf("微信 Native 下单失败: %v", err)
		}
		t.Logf("微信下单成功 code_url=%s", codeURL)
		if !strings.HasPrefix(codeURL, "weixin://") {
			t.Fatalf("code_url 格式异常: %s", codeURL)
		}
		if _, err := w.client.V3TransactionCloseOrder(ctx, orderNo); err != nil {
			t.Logf("关闭测试订单失败（不影响结论）: %v", err)
		} else {
			t.Logf("测试订单已关闭 %s", orderNo)
		}
	})

	t.Run("alipay", func(t *testing.T) {
		cfg := config.AlipayPayConfig{
			AppID:      os.Getenv("PAYMENT_ALIPAY_APP_ID"),
			PrivateKey: os.Getenv("PAYMENT_ALIPAY_PRIVATE_KEY"),
			PublicKey:  os.Getenv("PAYMENT_ALIPAY_PUBLIC_KEY"),
			NotifyURL:  "https://crane.aurvis.com.cn/admin/api/v1/membership/callbacks/alipay",
			ReturnURL:  "https://crane.aurvis.com.cn/admin/",
			IsProd:     true,
		}
		a, err := newAlipayPay(cfg)
		if err != nil {
			t.Fatalf("初始化支付宝客户端失败: %v", err)
		}
		orderNo := fmt.Sprintf("SMOKEALI%d", time.Now().UnixNano()%1e12)
		payURL, err := a.createPagePay(ctx, orderNo, 1, "CraneStarter 渠道自检")
		if err != nil {
			t.Fatalf("支付宝下单失败: %v", err)
		}
		t.Logf("支付宝支付链接已生成（长度 %d）", len(payURL))

		// 真正让网关校验签名：签名错误时页面会返回「验签错误」
		resp, err := http.Get(payURL) //nolint:gosec // 测试用固定网关地址
		if err != nil {
			t.Fatalf("访问支付宝网关失败: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		text := string(body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("支付宝网关返回 %d", resp.StatusCode)
		}
		if strings.Contains(text, "验签") || strings.Contains(text, "错误代码") {
			t.Fatalf("支付宝网关拒绝签名，前 300 字: %.300s", text)
		}
		t.Logf("支付宝网关已接受签名，页面大小 %d", len(body))
	})

	t.Run("apple", func(t *testing.T) {
		cfg := config.AppleConfig{
			BundleID:       os.Getenv("APPLE_BUNDLE_ID"),
			IssuerID:       os.Getenv("APPLE_ISSUER_ID"),
			KeyID:          os.Getenv("APPLE_KEY_ID"),
			PrivateKeyPath: os.Getenv("APPLE_PRIVATE_KEY_PATH"),
			Environment:    "production",
			RootCAPath:     os.Getenv("APPLE_ROOT_CA_PATH"),
		}
		c, err := newAppleClient(cfg)
		if err != nil {
			t.Fatalf("初始化苹果客户端失败: %v", err)
		}
		if _, err := c.rootPoolCached(ctx); err != nil {
			t.Fatalf("加载 Apple 根证书失败: %v", err)
		}
		// 用一个不存在的交易号探测鉴权：401 说明 JWT 不行，404 说明签名与 key 有效
		_, err = c.lookupTransaction(ctx, "0")
		if err == nil {
			t.Fatalf("不存在的交易号竟然查询成功")
		}
		if strings.Contains(err.Error(), "401") {
			t.Fatalf("Apple 鉴权失败（issuer/kid/私钥不匹配）: %v", err)
		}
		t.Logf("Apple 鉴权通过（预期 404）: %v", err)
	})
}
