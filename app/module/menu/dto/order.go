package dto

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
)

// OrderValue preserves JSON number presence, explicit null, and the JavaScript-number integer value for menu order.
type OrderValue struct {
	Set    bool
	Null   bool
	Number float64
}

// UnmarshalJSON records field presence and accepts null or a finite integer JSON number.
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
