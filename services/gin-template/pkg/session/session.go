// Package session 定义登录态校验的哨兵错误。
// service 层判定问题、middleware 层翻译成 HTTP 状态，双方只依赖这里的错误值，避免相互 import。
package session

import "errors"

var (
	// ErrNotFound 账号不存在（已删除或从未存在）
	ErrNotFound = errors.New("session user not found")
	// ErrDisabled 账号被禁用
	ErrDisabled = errors.New("session user disabled")
	// ErrRevoked token 已被吊销（改密、重置、强制下线）
	ErrRevoked = errors.New("session token revoked")
)
