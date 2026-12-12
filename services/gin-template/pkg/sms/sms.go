package sms

import (
	"errors"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/dysmsapi"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// Sender submits a static, approved inbox reminder template to Alibaba Cloud.
type Sender struct {
	cfg config.SMSConfig
}

func New(cfg config.SMSConfig) *Sender { return &Sender{cfg: cfg} }

func (s *Sender) Enabled() bool {
	return strings.TrimSpace(s.cfg.AccessKeyID) != "" && strings.TrimSpace(s.cfg.AccessKeySecret) != "" &&
		strings.TrimSpace(s.cfg.SignName) != "" && strings.TrimSpace(s.cfg.TemplateCode) != ""
}

func (s *Sender) Send(phone string) error {
	_, err := s.SendWithReceipt(phone)
	return err
}

func (s *Sender) SendWithReceipt(phone string) (string, error) {
	if !s.Enabled() {
		return "", errors.New("SMS channel is not configured")
	}
	client, err := dysmsapi.NewClientWithAccessKey(s.cfg.Region, s.cfg.AccessKeyID, s.cfg.AccessKeySecret)
	if err != nil {
		return "", err
	}
	req := dysmsapi.CreateSendSmsRequest()
	req.SetScheme("HTTPS")
	req.SetConnectTimeout(5 * time.Second)
	req.SetReadTimeout(10 * time.Second)
	req.PhoneNumbers = phone
	req.SignName = s.cfg.SignName
	req.TemplateCode = s.cfg.TemplateCode
	result, err := client.SendSms(req)
	if err != nil {
		return "", err
	}
	if result.Code != "OK" {
		return "", errors.New("SMS provider rejected the request")
	}
	return result.BizId, nil
}
