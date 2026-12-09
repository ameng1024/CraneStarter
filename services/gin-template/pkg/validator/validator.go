package validator

import (
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Init 初始化自定义验证器
func Init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 注册自定义验证规则
		if err := v.RegisterValidation("username", validateUsername); err != nil {
			panic(err)
		}
	}
}

// 用户名长度口径：6–20 个字符，不含空格。
// 后台创建账号、官网注册、Admin 后台新建用户共用这套规则。
const (
	UsernameMinLength = 6
	UsernameMaxLength = 20
)

// validateUsername 自定义用户名验证规则
func validateUsername(fl validator.FieldLevel) bool {
	return IsValidUsername(fl.Field().String())
}

// IsValidUsername 用户名是否合规：长度 6–20，且不含空白字符
func IsValidUsername(username string) bool {
	runes := []rune(username)
	if len(runes) < UsernameMinLength || len(runes) > UsernameMaxLength {
		return false
	}
	return !strings.ContainsAny(username, " \t\n\r")
}
