// Package mail 负责发送事务类邮件（验证码、通知）。
// 只支持 SMTP：465 走隐式 TLS，587/25 走 STARTTLS，够覆盖企业邮箱和主流邮件服务。
package mail

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// Sender 邮件发送接口
type Sender interface {
	// Enabled 是否配置了可用的发信通道
	Enabled() bool
	// Send 发送 HTML 邮件
	Send(to, subject, htmlBody string) error
}

type smtpSender struct {
	cfg config.MailConfig
}

// New 创建 SMTP 发送器；未配置时返回一个 Enabled() == false 的空实现
func New(cfg config.MailConfig) Sender {
	return &smtpSender{cfg: cfg}
}

func (s *smtpSender) Enabled() bool {
	return strings.TrimSpace(s.cfg.Host) != "" && strings.TrimSpace(s.cfg.Username) != ""
}

func (s *smtpSender) Send(to, subject, htmlBody string) error {
	if !s.Enabled() {
		return fmt.Errorf("mail: smtp not configured")
	}

	from := s.cfg.From
	if from == "" {
		from = s.cfg.Username
	}

	var fromHeader string
	if s.cfg.FromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", s.cfg.FromName), from)
	} else {
		fromHeader = from
	}

	msg := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"MIME-Version: 1.0",
		`Content-Type: text/html; charset="UTF-8"`,
		"Date: " + time.Now().Format(time.RFC1123Z),
		"",
		htmlBody,
	}, "\r\n")

	addr := net.JoinHostPort(s.cfg.Host, fmt.Sprint(s.cfg.Port))
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host) // pragma: allowlist secret

	// 465：先建 TLS 再握手；其余端口交给 smtp.SendMail 自动 STARTTLS
	if s.cfg.Port == 465 {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
		if err != nil {
			return fmt.Errorf("mail: dial tls %s: %w", addr, err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, s.cfg.Host)
		if err != nil {
			return fmt.Errorf("mail: new client: %w", err)
		}
		defer client.Close()

		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("mail: auth: %w", err)
		}
		if err := client.Mail(from); err != nil {
			return fmt.Errorf("mail: mail from: %w", err)
		}
		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("mail: rcpt: %w", err)
		}
		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("mail: data: %w", err)
		}
		if _, err := w.Write([]byte(msg)); err != nil {
			return fmt.Errorf("mail: write: %w", err)
		}
		if err := w.Close(); err != nil {
			return fmt.Errorf("mail: close: %w", err)
		}
		return client.Quit()
	}

	if err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("mail: send: %w", err)
	}
	return nil
}
