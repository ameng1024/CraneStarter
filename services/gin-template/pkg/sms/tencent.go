package sms

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tccommon "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tcssms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// ProviderError 腾讯云短信拒绝请求。保留错误码，接口层据此翻译成可读文案。
type ProviderError struct {
	Code    string
	Message string
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("SMS provider rejected the request: %s %s", e.Code, e.Message)
}

// IsCode 判断是否命中某个腾讯云错误码（错误码可能带命名空间，用包含匹配）。
func (e *ProviderError) IsCode(fragment string) bool {
	return e != nil && strings.Contains(e.Code, fragment)
}

// CodeSender 发送手机验证码短信。登录 / 注册 / 重置密码 / 绑定手机号
// 共用同一个腾讯云模板，模板里只有 {1} 一个变量，传 6 位验证码。
type CodeSender interface {
	Enabled() bool
	SendCode(ctx context.Context, phone, code string) error
}

type tencentCodeSender struct {
	cfg config.TencentSMSConfig
}

// NewCodeSender 创建腾讯云验证码短信发送器。配置不全会返回未启用状态，
// 由调用方决定开发环境回显还是生产环境拒绝。
func NewCodeSender(cfg config.TencentSMSConfig) CodeSender {
	return &tencentCodeSender{cfg: cfg}
}

func (s *tencentCodeSender) Enabled() bool {
	return strings.TrimSpace(s.cfg.SecretID) != "" &&
		strings.TrimSpace(s.cfg.SecretKey) != "" &&
		strings.TrimSpace(s.cfg.SdkAppID) != "" &&
		strings.TrimSpace(s.cfg.SignName) != "" &&
		strings.TrimSpace(s.cfg.TemplateID) != ""
}

func (s *tencentCodeSender) SendCode(ctx context.Context, phone, code string) error {
	if !s.Enabled() {
		return errors.New("SMS channel is not configured")
	}

	client, err := tcssms.NewClient(
		common.NewCredential(s.cfg.SecretID, s.cfg.SecretKey),
		s.region(),
		s.clientProfile(),
	)
	if err != nil {
		return err
	}

	request := tcssms.NewSendSmsRequest()
	request.SmsSdkAppId = common.StringPtr(strings.TrimSpace(s.cfg.SdkAppID))
	request.SignName = common.StringPtr(strings.TrimSpace(s.cfg.SignName))
	request.TemplateId = common.StringPtr(strings.TrimSpace(s.cfg.TemplateID))
	request.TemplateParamSet = []*string{common.StringPtr(code)}
	request.PhoneNumberSet = []*string{common.StringPtr(normalizePhone(phone))}

	response, err := client.SendSmsWithContext(ctx, request)
	if err != nil {
		var sdkErr *tccommon.TencentCloudSDKError
		if errors.As(err, &sdkErr) {
			return &ProviderError{Code: sdkErr.GetCode(), Message: sdkErr.GetMessage()}
		}
		return err
	}
	if response == nil || response.Response == nil {
		return errors.New("SMS provider returned an empty response")
	}

	statuses := response.Response.SendStatusSet
	if len(statuses) == 0 {
		return errors.New("SMS provider returned no send status")
	}
	for _, status := range statuses {
		if status == nil || status.Code == nil || *status.Code != "Ok" {
			code, message := "", ""
			if status != nil {
				code = deref(status.Code)
				message = deref(status.Message)
			}
			// 手机号级失败也按渠道拒绝返回，调用方能给出具体提示
			return &ProviderError{Code: code, Message: message}
		}
	}
	return nil
}

func (s *tencentCodeSender) region() string {
	if region := strings.TrimSpace(s.cfg.Region); region != "" {
		return region
	}
	return "ap-guangzhou"
}

func (s *tencentCodeSender) clientProfile() *profile.ClientProfile {
	cpf := profile.NewClientProfile()
	// 验证码接口要快失败：用户在前端等，超时久了只能重试，还可能收到两条短信。
	cpf.HttpProfile.ReqTimeout = 10
	return cpf
}

// normalizePhone 腾讯云要求 E.164 格式；本项目只收国内 11 位手机号。
func normalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if strings.HasPrefix(phone, "+") {
		return phone
	}
	return "+86" + phone
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
