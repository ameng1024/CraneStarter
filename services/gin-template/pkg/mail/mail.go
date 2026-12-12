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

	"github.com/google/uuid"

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
	_, err := s.SendWithReceipt(to, subject, htmlBody)
	return err
}

// SendWithReceipt returns a local Message-ID for matching SMTP logs.
func (s *smtpSender) SendWithReceipt(to, subject, htmlBody string) (string, error) {
	id := "<" + uuid.NewString() + "@crane.local>"
	return id, s.send(to, subject, htmlBody, id)
}

func (s *smtpSender) send(to, subject, htmlBody, id string) error {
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
		"Message-ID: " + id,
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

	deadline := time.Now().Add(15 * time.Second)
	dialer := &net.Dialer{Deadline: deadline}
	var conn net.Conn
	var err error
	if s.cfg.Port == 465 {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("mail: dial: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("mail: set deadline: %w", err)
	}

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("mail: new client: %w", err)
	}
	defer client.Close()
	if s.cfg.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("mail: start TLS: %w", err)
			}
		}
	}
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
	_ = client.Quit()
	return nil
}
