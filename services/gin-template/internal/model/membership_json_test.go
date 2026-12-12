package model

import (
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMembershipDatabaseJSONRoundTrip(t *testing.T) {
	// PostgreSQL and SQLite can return JSON in different driver representations.
	type column interface {
		sql.Scanner
		driver.Valuer
	}
	for _, tc := range []struct {
		name       string
		value      column
		target     column
		emptyJSON  string
		wrongShape string
	}{
		{"keys", &StringList{"vip", "会员", "a,b"}, new(StringList), "[]", `{"key":1}`},
		{"skus", &StringMap{"apple": "sku.demo", "wechat": "sku.wx"}, new(StringMap), "{}", `{"apple":42}`},
		{"callback", &JSONMap{"price": float64(990), "nested": map[string]any{"paid": true}}, new(JSONMap), "{}", `[1,2]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := tc.value.Value()
			require.NoError(t, err)
			require.IsType(t, "", raw)
			for _, v := range []any{raw, []byte(raw.(string))} {
				require.NoError(t, tc.target.Scan(v))
				require.Equal(t, tc.value, tc.target)
			}
			for _, invalid := range []any{tc.wrongShape, "{", 42} {
				require.Error(t, tc.target.Scan(invalid))
				require.Equal(t, tc.value, tc.target, "failed scans must not overwrite the previous value")
			}
			for _, empty := range []any{nil, "", []byte{}} {
				require.NoError(t, tc.target.Scan(raw))
				require.NoError(t, tc.target.Scan(empty))
				encoded, err := tc.target.Value()
				require.NoError(t, err)
				require.Equal(t, tc.emptyJSON, encoded)
			}
		})
	}
	_, err := (JSONMap{"unsupported": make(chan int)}).Value()
	require.Error(t, err)
}

func TestPlanDurationAndChannelBoundaries(t *testing.T) {
	p := Plan{DurationDays: 9998, AvailableChannels: StringList{ChannelApple, ChannelWechat}}
	require.False(t, p.IsLifetime())
	p.DurationDays++
	require.True(t, p.IsLifetime())
	require.True(t, p.AllowsChannel(ChannelWechat))
	require.False(t, p.AllowsChannel(ChannelAlipay))
	p.AvailableChannels = nil
	require.False(t, p.AllowsChannel(ChannelApple))
}
