package project

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func bindJSON(c *gin.Context, input any) string {
	err := c.ShouldBindBodyWithJSON(input)
	if err == nil {
		return ""
	}
	var failures validator.ValidationErrors
	if errors.As(err, &failures) {
		return validationMessage(err, input, "json")
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		switch typeErr.Field {
		case "name", "type", "description":
			return typeErr.Field + "：必须是字符串"
		case "isEnabled":
			return "isEnabled：必须是整数 0 或 1"
		case "ids":
			return "ids：必须是整数数组"
		default:
			return "请求体：必须是 JSON 对象"
		}
	}
	if errors.Is(err, io.EOF) {
		return "请求体：不能为空"
	}
	// time.Time.UnmarshalJSON reports format errors without the enclosing field.
	var dates struct {
		Start json.RawMessage `json:"effectiveTimeStart"`
		End   json.RawMessage `json:"effectiveTimeEnd"`
	}
	body, _ := c.Get(gin.BodyBytesKey)
	if raw, ok := body.([]byte); ok && json.Unmarshal(raw, &dates) == nil {
		for _, date := range []struct {
			name string
			raw  json.RawMessage
		}{
			{"effectiveTimeStart", dates.Start},
			{"effectiveTimeEnd", dates.End},
		} {
			if len(date.raw) > 0 && json.Unmarshal(date.raw, new(time.Time)) != nil {
				return date.name + "：必须是 RFC3339 时间"
			}
		}
	}
	return "请求体：JSON 格式不正确"
}

func validationMessage(err error, input any, tag string) string {
	var failures validator.ValidationErrors
	if !errors.As(err, &failures) {
		return "参数不合法"
	}
	requestType := reflect.TypeOf(input).Elem()
	messages := make([]string, 0, len(failures))
	for _, failure := range failures {
		field, index, indexed := strings.Cut(failure.StructField(), "[")
		if definition, ok := requestType.FieldByName(field); ok {
			field, _, _ = strings.Cut(definition.Tag.Get(tag), ",")
		}
		if indexed {
			field += "[" + index
		}
		var reason string
		switch failure.Tag() {
		case "required":
			reason = "不能为空"
		case "max":
			reason = "长度不能超过 " + failure.Param() + " 个字符"
		case "min":
			reason = "至少需要 " + failure.Param() + " 项"
		case "gt":
			reason = "必须是正整数"
		case "oneof":
			reason = "只允许 " + strings.Join(strings.Fields(failure.Param()), " 或 ")
		default:
			reason = "格式不正确"
		}
		messages = append(messages, field+"："+reason)
	}
	return strings.Join(messages, "；")
}

func listQueryFormatMessage(values url.Values) string {
	// Gin returns conversion errors without field names. Retry each typed
	// parameter in isolation to identify the field with an invalid value.
	for _, field := range []string{"isEnabled", "isSystemDefault", "createTimeStart", "createTimeEnd",
		"updateTimeStart", "updateTimeEnd", "effectiveTimeStart", "effectiveTimeEnd"} {
		if !values.Has(field) {
			continue
		}
		if err := binding.MapFormWithTag(new(ListRequest), url.Values{field: values[field]}, "form"); err != nil {
			switch field {
			case "isEnabled", "isSystemDefault":
				return field + "：必须是整数 0 或 1"
			default:
				return field + "：必须是 RFC3339 时间"
			}
		}
	}
	return "查询参数：格式不正确"
}
