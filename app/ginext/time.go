package ginext

import (
	"errors"
	"time"
)

// ParseISO8601 accepts the ISO 8601 date-time forms accepted by the Nest DTO boundary.
func ParseISO8601(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, errors.New("时间不能为空")
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z0700",
		"2006-01-02T15:04:05.999999999Z07",
		"2006-01-02T15:04:05,999999999Z07:00",
		"2006-01-02T15:04:05,999999999Z0700",
		"2006-01-02T15:04:05,999999999Z07",
		"2006-01-02T15:04Z07:00",
		"2006-01-02T15:04Z0700",
		"2006-01-02T15:04Z07",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999Z0700",
		"2006-01-02 15:04:05.999999999Z07",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05Z0700",
		"2006-01-02 15:04:05Z07",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), nil
		}
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed.UTC(), nil
		}
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed.UTC(), nil
	}
	return time.Time{}, errors.New("时间格式无效")
}

// AssertDateRange rejects a range whose start is later than its end.
func AssertDateRange(from, to string) error {
	if from == "" || to == "" {
		return nil
	}
	start, err := ParseISO8601(from)
	if err != nil {
		return err
	}
	end, err := ParseISO8601(to)
	if err != nil {
		return err
	}
	if start.After(end) {
		return errors.New("开始时间不能晚于结束时间")
	}
	return nil
}
