package api

import (
	"errors"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// init 包初始化函数：import 本包时自动执行一次（database/sql 驱动注册同款机制）
// 职责：配置校验引擎——报错时用 JSON 字段名（"name"）而不是 Go 字段名（"Name"）
func init() {
	// binding.Validator.Engine() 取出底层校验器；类型断言成 *validator.Validate
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// RegisterTagNameFunc：注册"字段名显示函数"，校验报错时引擎会来问它
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			// 取 json tag 里逗号前的部分（"name" ← json:"name,omitempty"）
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" { // "-" 表示该字段不参与 JSON
				return ""
			}
			return name
		})
	}
}

func bindErrorMessage(err error) string {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) && len(verrs) > 0 {
		fe := verrs[0] // 一次只报第一个错误，提示清晰不轰炸
		switch fe.Tag() {
		case "required":
			return "缺少必填字段: " + fe.Field() // 此处的 Field() 已是 JSON 名（validate.go 配置的效果）
		default:
			return "字段 " + fe.Field() + " 校验失败(" + fe.Tag() + ")"
		}
	}
	return "请求参数格式错误" // JSON 根本解析不了等"非校验类"错误的兜底
}
