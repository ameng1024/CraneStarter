package service

import (
	"context"
	"testing"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

type fakeAppVersionRepository struct {
	policy *model.AppVersionPolicy
}

func (r *fakeAppVersionRepository) List(context.Context) ([]*model.AppVersionPolicy, error) {
	if r.policy == nil {
		return nil, nil
	}
	return []*model.AppVersionPolicy{r.policy}, nil
}

func (r *fakeAppVersionRepository) GetByPlatform(context.Context, string) (*model.AppVersionPolicy, error) {
	return r.policy, nil
}

func (r *fakeAppVersionRepository) Create(context.Context, *model.AppVersionPolicy) error {
	return nil
}

func (r *fakeAppVersionRepository) Update(context.Context, *model.AppVersionPolicy) error {
	return nil
}

func TestCompareAppVersion(t *testing.T) {
	cases := []struct {
		left, right string
		want        int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2", "1.2.0", 0},
		{"1.2.9", "1.3.0", -1},
		{"2.0.0", "1.9.9", 1},
	}
	for _, item := range cases {
		got, err := compareAppVersion(item.left, item.right)
		if err != nil {
			t.Fatalf("compare %s/%s: %v", item.left, item.right, err)
		}
		if got != item.want {
			t.Fatalf("compare %s/%s = %d, want %d", item.left, item.right, got, item.want)
		}
	}
}

func TestCheckAppVersionForceUpdate(t *testing.T) {
	repo := &fakeAppVersionRepository{policy: &model.AppVersionPolicy{
		Platform:      model.AppPlatformIOS,
		MinVersion:    "1.3.0",
		LatestVersion: "1.4.0",
		Enabled:       true,
	}}
	svc := NewAppVersionService(repo)

	result, err := svc.Check(context.Background(), model.AppPlatformIOS, "1.2.9")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Configured || !result.ForceUpdate || !result.HasUpdate {
		t.Fatalf("unexpected result: %+v", result)
	}

	result, err = svc.Check(context.Background(), model.AppPlatformIOS, "1.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if result.ForceUpdate || !result.HasUpdate {
		t.Fatalf("unexpected result: %+v", result)
	}

	result, err = svc.Check(context.Background(), model.AppPlatformIOS, "1.4.0")
	if err != nil {
		t.Fatal(err)
	}
	if result.ForceUpdate || result.HasUpdate {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCheckAppVersionDisabled(t *testing.T) {
	repo := &fakeAppVersionRepository{policy: &model.AppVersionPolicy{
		Platform:      model.AppPlatformIOS,
		MinVersion:    "2.0.0",
		LatestVersion: "2.1.0",
		Enabled:       false,
	}}
	svc := NewAppVersionService(repo)

	result, err := svc.Check(context.Background(), model.AppPlatformIOS, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if result.ForceUpdate || result.HasUpdate {
		t.Fatalf("disabled policy should not update: %+v", result)
	}
}
