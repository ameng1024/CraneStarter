package membership

import (
	"testing"
	"time"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

func TestResolveNewExpire(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	old := now.Add(10 * 24 * time.Hour)
	expired := now.Add(-5 * 24 * time.Hour)

	plan := func(days int, strategy string) *model.Plan {
		return &model.Plan{DurationDays: days, StackStrategy: strategy}
	}

	t.Run("首次发放按天数计算", func(t *testing.T) {
		got := resolveNewExpire(nil, false, grantRequest{Plan: plan(30, model.StackAppend)}, now)
		want := now.Add(30 * 24 * time.Hour)
		if got == nil || !got.Equal(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("续期在剩余有效期上叠加", func(t *testing.T) {
		got := resolveNewExpire(&old, true, grantRequest{Plan: plan(30, model.StackAppend)}, now)
		want := old.Add(30 * 24 * time.Hour)
		if got == nil || !got.Equal(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("已过期从当前时间重新计算", func(t *testing.T) {
		got := resolveNewExpire(&expired, true, grantRequest{Plan: plan(30, model.StackAppend)}, now)
		want := now.Add(30 * 24 * time.Hour)
		if got == nil || !got.Equal(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("覆盖策略直接重算", func(t *testing.T) {
		got := resolveNewExpire(&old, true, grantRequest{Plan: plan(30, model.StackReplace)}, now)
		want := now.Add(30 * 24 * time.Hour)
		if got == nil || !got.Equal(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("永久权益叠加后仍是永久", func(t *testing.T) {
		got := resolveNewExpire(nil, true, grantRequest{Plan: plan(30, model.StackAppend)}, now)
		if got != nil {
			t.Fatalf("got %v, want nil", got)
		}
	})

	t.Run("永久权益不会被覆盖策略缩短", func(t *testing.T) {
		got := resolveNewExpire(nil, true, grantRequest{Plan: plan(30, model.StackReplace)}, now)
		if got != nil {
			t.Fatalf("got %v, want nil", got)
		}
	})

	t.Run("永久套餐发放永久权益", func(t *testing.T) {
		got := resolveNewExpire(nil, false, grantRequest{Plan: plan(9999, model.StackAppend)}, now)
		if got != nil {
			t.Fatalf("got %v, want nil", got)
		}
	})

	t.Run("苹果权威到期时间直接覆盖", func(t *testing.T) {
		appleExpire := now.Add(365 * 24 * time.Hour)
		got := resolveNewExpire(&old, true, grantRequest{
			Plan:           plan(30, model.StackAppend),
			ExpireOverride: &appleExpire,
		}, now)
		if got == nil || !got.Equal(appleExpire) {
			t.Fatalf("got %v, want %v", got, appleExpire)
		}
	})
}

func TestParseCents(t *testing.T) {
	cases := map[string]int64{
		"0.01":  1,
		"9.90":  990,
		"199":   19900,
		"0.005": 1,
	}
	for input, want := range cases {
		got, err := parseCents(input)
		if err != nil {
			t.Fatalf("parseCents(%q) error: %v", input, err)
		}
		if got != want {
			t.Fatalf("parseCents(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestFormatCents(t *testing.T) {
	if got := formatCents(1990); got != "19.90" {
		t.Fatalf("formatCents(1990) = %q", got)
	}
}

func TestNewVoucherCode(t *testing.T) {
	code, err := newVoucherCode()
	if err != nil {
		t.Fatalf("newVoucherCode error: %v", err)
	}
	if len(code) != len("CS-XXXX-XXXX-XXXX") || code[:3] != "CS-" {
		t.Fatalf("unexpected code format: %s", code)
	}
}
