package presence

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"
)

func jsonMarshal(v any) ([]byte, error)   { return json.Marshal(v) }
func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

func sortSessionsByLastSeen(list []Session) {
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].LastSeenAt.After(list[j].LastSeenAt)
	})
}

func sortVersionCounts(list []VersionCount) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Platform != list[j].Platform {
			return list[i].Platform < list[j].Platform
		}
		if list[i].Count != list[j].Count {
			return list[i].Count > list[j].Count
		}
		return list[i].Version > list[j].Version
	})
}

// AllowHeartbeat 心跳限流：同一 用户+设备 在 minInterval 内重复上报直接丢弃写操作。
// 用 SET NX EX 实现，天然的原子操作，Redis 挂了时按放行处理（宁可多写，不可误杀在线）。
func (s *RedisStore) AllowHeartbeat(ctx context.Context, userID string, deviceID string, minInterval time.Duration) bool {
	if minInterval <= 0 {
		return true
	}
	key := fmt.Sprintf(rateLimitFmt, userID, deviceID)
	ok, err := s.rdb.SetNX(ctx, key, strconv.FormatInt(s.now().Unix(), 10), minInterval).Result()
	if err != nil {
		return true
	}
	return ok
}
