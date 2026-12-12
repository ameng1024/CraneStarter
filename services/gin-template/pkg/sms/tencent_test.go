package sms

import (
	"testing"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

func TestTencentCodeSenderEnabled(t *testing.T) {
	full := config.TencentSMSConfig{
		SecretID:   "id",
		SecretKey:  "key",
		SdkAppID:   "1400000000",
		SignName:   "CraneStarter",
		TemplateID: "2797623",
	}
	if !NewCodeSender(full).Enabled() {
		t.Fatal("配置齐全应视为已启用")
	}
	for _, broken := range []config.TencentSMSConfig{
		{},
		{SecretID: "id", SecretKey: "key", SdkAppID: "1400000000", SignName: "CraneStarter"},
		{SecretID: "id", SecretKey: "key", SdkAppID: "1400000000", TemplateID: "2797623"},
		{SecretID: "id", SecretKey: "key", SignName: "CraneStarter", TemplateID: "2797623"},
	} {
		if NewCodeSender(broken).Enabled() {
			t.Fatalf("缺字段不应启用: %+v", broken)
		}
	}
}

func TestNormalizePhone(t *testing.T) {
	cases := map[string]string{
		"13800138000":     "+8613800138000",
		" +8613800138000": "+8613800138000",
	}
	for input, want := range cases {
		if got := normalizePhone(input); got != want {
			t.Fatalf("normalizePhone(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestProviderErrorCodeMatch(t *testing.T) {
	err := &ProviderError{
		Code:    "FailedOperation.SignatureIncorrectOrUnapproved",
		Message: "signature is not approved",
	}
	if !err.IsCode("Signature") {
		t.Fatal("应命中签名错误码")
	}
	if err.IsCode("Template") {
		t.Fatal("不应命中模板错误码")
	}
}
