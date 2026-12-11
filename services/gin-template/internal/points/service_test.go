package points

import "testing"

func TestComputeEarnPoints(t *testing.T) {
	cases := []struct {
		amount int64
		rate   int64
		want   int64
	}{
		{990, 1, 9},   // 9.9 元，不足 1 元不计
		{1000, 1, 10}, // 10 元
		{1000, 5, 50}, // 10 元 × 5
		{99, 10, 0},   // 不足 1 元
		{0, 1, 0},     // 0 元
		{1000, 0, 0},  // 比例为 0 不返
	}
	for _, c := range cases {
		if got := computeEarnPoints(c.amount, c.rate); got != c.want {
			t.Fatalf("computeEarnPoints(%d,%d)=%d, want %d", c.amount, c.rate, got, c.want)
		}
	}
}
