package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

type fakeVerifyCodeRepo struct {
	items  []*model.VerifyCode
	nextID uint
}

func (r *fakeVerifyCodeRepo) Create(_ context.Context, code *model.VerifyCode) error {
	r.nextID++
	code.ID = r.nextID
	code.CreatedAt = time.Now()
	r.items = append(r.items, code)
	return nil
}

func (r *fakeVerifyCodeRepo) Delete(_ context.Context, id uint) error {
	kept := r.items[:0]
	for _, item := range r.items {
		if item.ID != id {
			kept = append(kept, item)
		}
	}
	r.items = kept
	return nil
}

func (r *fakeVerifyCodeRepo) Latest(_ context.Context, phone, scene string) (*model.VerifyCode, error) {
	for i := len(r.items) - 1; i >= 0; i-- {
		item := r.items[i]
		if item.Phone == phone && item.Scene == scene && !item.Used {
			return item, nil
		}
	}
	return nil, nil
}

func (r *fakeVerifyCodeRepo) LastCreated(_ context.Context, phone, scene string) (*model.VerifyCode, error) {
	for i := len(r.items) - 1; i >= 0; i-- {
		item := r.items[i]
		if item.Phone == phone && item.Scene == scene {
			return item, nil
		}
	}
	return nil, nil
}

func (r *fakeVerifyCodeRepo) CountSince(_ context.Context, phone string, since time.Time) (int64, error) {
	var count int64
	for _, item := range r.items {
		if item.Phone == phone && item.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (r *fakeVerifyCodeRepo) MarkUsed(_ context.Context, id uint) error {
	for _, item := range r.items {
		if item.ID == id {
			item.Used = true
		}
	}
	return nil
}

func (r *fakeVerifyCodeRepo) IncreaseAttempts(_ context.Context, id uint) error {
	for _, item := range r.items {
		if item.ID == id {
			item.Attempts++
		}
	}
	return nil
}

type fakeCodeSender struct {
	enabled bool
	err     error
	phones  []string
	codes   []string
}

func (s *fakeCodeSender) Enabled() bool { return s.enabled }

func (s *fakeCodeSender) SendCode(_ context.Context, phone, code string) error {
	if s.err != nil {
		return s.err
	}
	s.phones = append(s.phones, phone)
	s.codes = append(s.codes, code)
	return nil
}

func newTestPhoneCodes(mode string, sender *fakeCodeSender) (*PhoneCodeService, *fakeVerifyCodeRepo) {
	repo := &fakeVerifyCodeRepo{}
	cfg := &config.Config{}
	cfg.Server.Mode = mode
	cfg.JWT.Secret = "test-secret"
	svc := NewPhoneCodeService(repo, sender, cfg)
	return svc, repo
}

func TestPhoneCodeDevModeEchoAndConsumeOnce(t *testing.T) {
	svc, _ := newTestPhoneCodes("debug", &fakeCodeSender{})

	resp, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.DebugCode == "" {
		t.Fatal("开发环境未回显验证码")
	}
	if err := svc.Consume(context.Background(), "13800138000", PhoneSceneLogin, resp.DebugCode); err != nil {
		t.Fatalf("首次校验失败: %v", err)
	}
	// 一次性：同一个验证码不能用第二次
	if err := svc.Consume(context.Background(), "13800138000", PhoneSceneLogin, resp.DebugCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("重复校验应失败，实际 %v", err)
	}
}

func TestPhoneCodeReleaseModeRequiresSMSChannel(t *testing.T) {
	svc, _ := newTestPhoneCodes("release", &fakeCodeSender{})

	_, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, "")
	if !errors.Is(err, ErrSMSNotConfigured) {
		t.Fatalf("生产环境未配置短信应返回 ErrSMSNotConfigured，实际 %v", err)
	}
}

func TestPhoneCodeCooldown(t *testing.T) {
	svc, _ := newTestPhoneCodes("debug", &fakeCodeSender{})

	if _, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, ""); !errors.Is(err, ErrCodeTooFrequent) {
		t.Fatalf("60 秒内重复发送应被拦，实际 %v", err)
	}
	// 场景隔离：另一个场景不受该场景冷却影响，但会受同号小时上限约束
	if _, err := svc.Send(context.Background(), "13800138000", PhoneSceneRegister, ""); err != nil {
		t.Fatalf("不同场景不应共享冷却: %v", err)
	}
}

func TestPhoneCodeCooldownSurvivesConsumption(t *testing.T) {
	svc, _ := newTestPhoneCodes("debug", &fakeCodeSender{})

	resp, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Consume(context.Background(), "13800138000", PhoneSceneLogin, resp.DebugCode); err != nil {
		t.Fatal(err)
	}
	// 验证码用掉了，60 秒冷却仍然生效，避免拿同一场景刷短信
	if _, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, ""); !errors.Is(err, ErrCodeTooFrequent) {
		t.Fatalf("消费后 60 秒内仍应限流，实际 %v", err)
	}
}

func TestPhoneCodeSenderFailureRollsBack(t *testing.T) {
	sender := &fakeCodeSender{enabled: true, err: errors.New("provider down")}
	svc, repo := newTestPhoneCodes("release", sender)

	if _, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, ""); err == nil {
		t.Fatal("短信发送失败应向上返回错误")
	}
	if len(repo.items) != 0 {
		t.Fatalf("发送失败应删除验证码记录，剩余 %d 条", len(repo.items))
	}
}

func TestPhoneCodeWrongAttemptsLimit(t *testing.T) {
	sender := &fakeCodeSender{enabled: true}
	svc, _ := newTestPhoneCodes("release", sender)

	resp, err := svc.Send(context.Background(), "13800138000", PhoneSceneReset, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(sender.codes) != 1 {
		t.Fatal("未调用短信发送")
	}
	code := sender.codes[0]
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	if resp.DebugCode != "" {
		t.Fatal("生产环境不应回显验证码")
	}

	for i := 0; i < PhoneCodeMaxAttempts; i++ {
		if err := svc.Consume(context.Background(), "13800138000", PhoneSceneReset, wrong); !errors.Is(err, ErrCodeInvalid) {
			t.Fatalf("第 %d 次错误验证码应失败，实际 %v", i+1, err)
		}
	}
	// 错满 5 次后，正确验证码也作废，必须重新获取
	if err := svc.Consume(context.Background(), "13800138000", PhoneSceneReset, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("错误次数用尽后正确验证码也应失效，实际 %v", err)
	}
}

func TestPhoneCodeExpired(t *testing.T) {
	svc, repo := newTestPhoneCodes("debug", &fakeCodeSender{})

	resp, err := svc.Send(context.Background(), "13800138000", PhoneSceneLogin, "")
	if err != nil {
		t.Fatal(err)
	}
	repo.items[0].ExpiresAt = time.Now().Add(-time.Second)
	if err := svc.Consume(context.Background(), "13800138000", PhoneSceneLogin, resp.DebugCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("过期验证码应失败，实际 %v", err)
	}
}

func TestPhoneValidation(t *testing.T) {
	cases := map[string]bool{
		"13800138000":  true,
		"19912345678":  true,
		"12800138000":  false,
		"23800138000":  false,
		"1380013800":   false,
		"138001380001": false,
		"1380013800a":  false,
	}
	for phone, want := range cases {
		if got := isPhone(phone); got != want {
			t.Fatalf("isPhone(%q)=%v, want %v", phone, got, want)
		}
	}
}
