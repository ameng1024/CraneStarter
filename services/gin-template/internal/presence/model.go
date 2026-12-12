package presence

import (
	"errors"
	"time"
)

// Platform 客户端平台。心跳只接受白名单内的值，避免脏数据污染统计。
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
	PlatformWeb     Platform = "web"
	PlatformMacOS   Platform = "macos"
	PlatformWindows Platform = "windows"
	PlatformHarmony Platform = "harmony"
)

var validPlatforms = map[Platform]struct{}{
	PlatformIOS:     {},
	PlatformAndroid: {},
	PlatformWeb:     {},
	PlatformMacOS:   {},
	PlatformWindows: {},
	PlatformHarmony: {},
}

// Valid 判断平台是否在白名单内。
func (p Platform) Valid() bool {
	_, ok := validPlatforms[p]
	return ok
}

// AllPlatforms 返回全部合法平台，用于统计时遍历。
func AllPlatforms() []Platform {
	return []Platform{
		PlatformIOS, PlatformAndroid, PlatformWeb,
		PlatformMacOS, PlatformWindows, PlatformHarmony,
	}
}

// Session 是一条在线会话记录：一个用户的一个设备。
// 同一账号在 iOS、安卓、Web 同时在线会产生多条记录。
type Session struct {
	UserID     string    `json:"user_id"`
	DeviceID   string    `json:"device_id"`
	Platform   Platform  `json:"platform"`
	AppVersion string    `json:"app_version,omitempty"`
	OSVersion  string    `json:"os_version,omitempty"`
	Channel    string    `json:"channel,omitempty"`
	IP         string    `json:"ip,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
	ExpireAt   time.Time `json:"expire_at"`
}

// Heartbeat 是客户端上报的心跳入参。
type Heartbeat struct {
	DeviceID   string   `json:"device_id" binding:"required"`
	Platform   Platform `json:"platform" binding:"required"`
	AppVersion string   `json:"app_version"`
	OSVersion  string   `json:"os_version"`
	Channel    string   `json:"channel"`
}

// ListQuery 在线列表查询条件。分页在内存中完成，适合单页几千条以内的后台场景。
type ListQuery struct {
	Platform   Platform // 空表示不限
	AppVersion string   // 空表示不限，支持前缀匹配
	UserID     string   // 空表示不限
	Keyword    string   // 匹配 user_id / device_id
	Page       int
	PageSize   int
}

// ListResult 在线列表结果。
type ListResult struct {
	Items       []Session `json:"items"`
	Total       int       `json:"total"`
	Page        int       `json:"page"`
	PageSize    int       `json:"page_size"`
	Truncated   bool      `json:"truncated"` // 命中扫描上限，Total 可能偏小
	GeneratedAt time.Time `json:"generated_at"`
}

// VersionCount 版本分布的一项。
type VersionCount struct {
	Platform Platform `json:"platform"`
	Version  string   `json:"version"`
	Count    int      `json:"count"`
}

// Snapshot 是「在线人数历史」的一个采样点。
// 采样由服务端每 5 分钟落一次，只保留最近 25 小时，够画 24 小时曲线。
type Snapshot struct {
	At         time.Time      `json:"at"`
	Total      int            `json:"total"`
	ByPlatform map[string]int `json:"by_platform"`
}

// Stats 在线总览。
type Stats struct {
	VersionsTruncated bool           `json:"versions_truncated"`
	Total             int            `json:"total"`
	ByPlatform        map[string]int `json:"by_platform"`
	ByVersion         []VersionCount `json:"by_version"`
	GeneratedAt       time.Time      `json:"generated_at"`
}

var (
	// ErrNotFound 会话不存在（已离线或从未上报）。
	ErrNotFound = errors.New("presence: session not found")
	// ErrInvalidHeartbeat 心跳参数不合法。
	ErrInvalidHeartbeat = errors.New("presence: invalid heartbeat payload")
	// ErrUnavailable 存储不可用。
	ErrUnavailable = errors.New("presence: store unavailable")
)
