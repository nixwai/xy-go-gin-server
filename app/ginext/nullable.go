package ginext

import (
	"bytes"
	"encoding/json"
)

// NullableString 保留 JSON 字段省略与显式 null 之间的区别。
type NullableString struct {
	// Set 表示该字段在 JSON 中出现过。
	Set bool
	// Set 为 true 时，Value 为 nil 表示显式 null，非 nil 保存字符串值；Set 为 false 表示字段缺失。
	Value *string
}

// UnmarshalJSON 记录字段是否出现，并接受 JSON 字符串或 null。
func (v *NullableString) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	v.Value = &value
	return nil
}

// StringValue 返回底层字符串；值为 null 时返回空字符串。
func (v NullableString) StringValue() string {
	if v.Value == nil {
		return ""
	}
	return *v.Value
}

// NullableBool 保留 JSON 字段省略与显式 null 之间的区别。
type NullableBool struct {
	// Set 表示该字段在 JSON 中出现过。
	Set bool
	// Set 为 true 时，Value 为 nil 表示显式 null，非 nil 保存布尔值；Set 为 false 表示字段缺失。
	Value *bool
}

// UnmarshalJSON 记录字段是否出现，并接受 JSON 布尔值或 null。
func (v *NullableBool) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Value = nil
		return nil
	}
	var value bool
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	v.Value = &value
	return nil
}

// NullableInt 保留 JSON 字段省略与显式 null 之间的区别。
type NullableInt struct {
	// Set 表示该字段在 JSON 中出现过。
	Set bool
	// Set 为 true 时，Value 为 nil 表示显式 null，非 nil 保存整数值；Set 为 false 表示字段缺失。
	Value *int
}

// UnmarshalJSON 记录字段是否出现，并接受 JSON 整数或 null。
func (v *NullableInt) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Value = nil
		return nil
	}
	parsed, err := parseJSONValue(data)
	if err != nil {
		return err
	}
	value, err := jsonNumberToInt(parsed, 0)
	if err != nil {
		return err
	}
	integer := int(value)
	v.Value = &integer
	return nil
}
