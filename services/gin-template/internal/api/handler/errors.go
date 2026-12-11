package handler

import (
	"strings"
)

// trimErrorPrefix 去掉包装错误的英文前缀，只把中文提示返回给前端
func trimErrorPrefix(err error, prefix string) string {
	message := err.Error()
	if idx := strings.Index(message, prefix); idx >= 0 {
		return message[idx+len(prefix):]
	}
	if idx := strings.Index(message, ": "); idx >= 0 {
		return message[idx+2:]
	}
	return message
}
