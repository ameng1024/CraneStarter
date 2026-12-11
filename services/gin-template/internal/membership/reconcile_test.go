package membership

import (
	"strings"
	"testing"
)

func TestParseYuanToCents(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"0.01", 1},
		{"1", 100},
		{"1.5", 150},
		{"¥1,299.00", 129900},
		{" 12.30 元 ", 1230},
		{"-9.90", -990},
	}
	for _, c := range cases {
		got, err := parseYuanToCents(c.in)
		if err != nil {
			t.Fatalf("%q: unexpected error %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("%q: got %d, want %d", c.in, got, c.want)
		}
	}
	if _, err := parseYuanToCents(""); err == nil {
		t.Fatal("empty amount should fail")
	}
}

func TestParseBillWechat(t *testing.T) {
	// 微信账单：开头一堆说明行 + 汇总行，列顺序有冗余
	csv := "微信支付账单明细\n" +
		"商户号,12345\n" +
		"交易时间,公众账号ID,商户订单号,微信订单号,交易状态,订单金额(元)\n" +
		"2026-12-10 10:00:00,wx123,M20261210100000000001,4200001234,SUCCESS,¥9.90\n" +
		"2026-12-10 11:00:00,wx123,M20261210110000000002,4200005678,REFUND,0.01\n" +
		"总交易单数,2\n"
	rows, err := ParseBill([]byte(csv))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(rows), rows)
	}
	if rows[0].OrderNo != "M20261210100000000001" || rows[0].Amount != 990 || rows[0].TradeNo != "4200001234" {
		t.Fatalf("unexpected first row: %+v", rows[0])
	}
	if normalizeBillStatus(rows[0].Status) != billStatusSuccess {
		t.Fatalf("status should be success: %s", rows[0].Status)
	}
	if normalizeBillStatus(rows[1].Status) != billStatusRefunded {
		t.Fatalf("status should be refunded: %s", rows[1].Status)
	}
}

func TestParseBillAlipay(t *testing.T) {
	csv := "支付宝交易记录明细查询\n" +
		"商户订单号,支付宝交易号,交易状态,订单金额\n" +
		"202612100001,2026121022001,交易成功,19.90\n" +
		"202612100002,2026121022002,退款成功,9.90\n"
	rows, err := ParseBill([]byte(csv))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(rows) != 2 || rows[0].Amount != 1990 || rows[1].Amount != 990 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if normalizeBillStatus(rows[0].Status) != billStatusSuccess || normalizeBillStatus(rows[1].Status) != billStatusRefunded {
		t.Fatalf("status normalize wrong: %s / %s", rows[0].Status, rows[1].Status)
	}
}

func TestParseBillRejectsGarbage(t *testing.T) {
	if _, err := ParseBill([]byte("hello\nworld")); err == nil {
		t.Fatal("garbage should not parse")
	}
	// 只有表头没有明细
	if _, err := ParseBill([]byte("商户订单号,订单金额\n")); err == nil || !strings.Contains(err.Error(), "为空") {
		t.Fatalf("empty bill should fail with ErrBillEmpty, got %v", err)
	}
}

func TestNormalizeBillStatus(t *testing.T) {
	cases := map[string]string{
		"SUCCESS": billStatusSuccess,
		"交易成功":    billStatusSuccess,
		"REFUND":  billStatusRefunded,
		"已全额退款":   billStatusRefunded,
		"CLOSED":  billStatusOther,
		"交易关闭":    billStatusOther,
	}
	for in, want := range cases {
		if got := normalizeBillStatus(in); got != want {
			t.Fatalf("%q: got %s, want %s", in, got, want)
		}
	}
}
