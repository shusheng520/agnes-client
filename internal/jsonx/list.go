// Package jsonx 提供各家 API 响应解析的通用工具。
package jsonx

import "encoding/json"

// listWrapperKeys 是各家 API 包装列表时常用的字段名。
var listWrapperKeys = []string{"data", "hydra:member", "list", "items", "messages", "models"}

// UnmarshalList 解析可能被包装的 JSON 列表，兼容以下形式：
//
//	[...]                    裸数组
//	{"data": [...]}          常见包装（也支持 hydra:member / list / items / messages / models）
//	{"data": {"list": [...]}} 二级包装
//
// 第二个返回值表示是否成功解析出列表（列表可能为空）。
func UnmarshalList[T any](raw []byte) ([]T, bool) {
	var list []T
	if json.Unmarshal(raw, &list) == nil {
		return list, true
	}

	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return nil, false
	}
	for _, key := range listWrapperKeys {
		inner, ok := obj[key]
		if !ok {
			continue
		}
		if json.Unmarshal(inner, &list) == nil {
			return list, true
		}
		// 二级包装，例如 {"data": {"list": [...]}}
		if nested, ok := UnmarshalList[T](inner); ok {
			return nested, true
		}
	}
	return nil, false
}
