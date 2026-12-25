package ginext

import (
	"bytes"
	"encoding/json"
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
