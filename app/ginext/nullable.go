package ginext

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
)

// NullableString preserves the distinction between an omitted JSON field and an explicit null.
type NullableString struct {
	Set   bool
	Value *string
}

// UnmarshalJSON records field presence and accepts either a JSON string or null.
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

// StringValue returns the underlying string, or an empty string when null.
func (v NullableString) StringValue() string {
	if v.Value == nil {
		return ""
	}
	return *v.Value
}

// NullableBool preserves the distinction between an omitted JSON field and an explicit null.
type NullableBool struct {
	Set   bool
	Value *bool
}

// UnmarshalJSON records field presence and accepts either a JSON boolean or null.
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

// NullableInt preserves the distinction between an omitted JSON field and an explicit null.
// Number keeps the finite JavaScript integer value when it is outside Go int range.
type NullableInt struct {
	Set    bool
	Value  *int
	Number *float64
}

// UnmarshalJSON records field presence and accepts either a JSON integer or null.
func (v *NullableInt) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Set = true
		v.Value = nil
		v.Number = nil
		return nil
	}
	parsed, err := parseJSONValue(data)
	if err != nil {
		return err
	}
	return assignNullableIntNumber(v, parsed)
}

func assignNullableIntNumber(v *NullableInt, item value) error {
	if item.kind == valueNull {
		v.Set = true
		v.Value = nil
		v.Number = nil
		return nil
	}
	if item.kind != valueNumber || math.IsNaN(item.num) || math.IsInf(item.num, 0) || math.Trunc(item.num) != item.num {
		return errors.New("JSON number is not an integer")
	}
	number := item.num
	v.Set = true
	v.Number = &number
	v.Value = nil
	fitsInt := strconv.IntSize == 64 && number >= -9223372036854775808.0 && number < 9223372036854775808.0
	if strconv.IntSize == 32 {
		fitsInt = number >= -2147483648 && number <= 2147483647
	}
	if fitsInt {
		integer := int(number)
		v.Value = &integer
	}
	return nil
}
