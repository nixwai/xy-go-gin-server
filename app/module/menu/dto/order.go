package dto

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
)

// OrderValue 保留菜单排序字段是否出现、是否为显式 null，以及可超出 Go int 范围的整数数值。
type OrderValue struct {
	// Set 表示排序字段在 JSON 中出现过。
	Set bool
	// Null 表示排序字段为显式 JSON null。
	Null bool
	// Number 保存排序字段的有限整数 JSON 数值。
	Number float64
}

// UnmarshalJSON 记录字段是否出现，并接受 null 或有限的整数 JSON 数值。
func (v *OrderValue) UnmarshalJSON(data []byte) error {
	v.Set = true
	v.Null = false
	v.Number = 0
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		v.Null = true
		return nil
	}
	if len(trimmed) == 0 || trimmed[0] != '-' && (trimmed[0] < '0' || trimmed[0] > '9') || !json.Valid(trimmed) {
		return errors.New("JSON number is not an integer")
	}
	number, err := strconv.ParseFloat(string(trimmed), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return err
	}
	if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number {
		return errors.New("JSON number is not an integer")
	}
	v.Number = number
	return nil
}
