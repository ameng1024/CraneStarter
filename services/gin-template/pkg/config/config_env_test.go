package config

import (
	"os"
	"testing"
)

func TestPaymentEnvOverrides(t *testing.T) {
	path := t.TempDir() + "/config.yaml"
	if err := os.WriteFile(path, []byte("server:\n  mode: debug\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PAYMENT_WECHAT_APP_ID", "wx_test_app")
	t.Setenv("APPLE_BUNDLE_ID", "cn.crane.demo")
	t.Setenv("APPLE_REVOKE_ON_REFUND", "false")

	cfg, err := LoadWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Payment.Wechat.AppID != "wx_test_app" {
		t.Fatalf("wechat app id = %q", cfg.Payment.Wechat.AppID)
	}
	if cfg.Apple.BundleID != "cn.crane.demo" {
		t.Fatalf("apple bundle = %q", cfg.Apple.BundleID)
	}
	if cfg.Apple.RevokeOnRefund {
		t.Fatal("revoke_on_refund 应为 false")
	}
}
