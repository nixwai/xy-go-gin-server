package ginext

import (
	"errors"
	"strings"
	"time"
)

// ParseISO8601 accepts the ISO 8601 date-time forms accepted by the Nest DTO boundary.
func ParseISO8601(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("时间不能为空")
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02",
	} {
		var parsed time.Time
		var err error
		if strings.Contains(layout, "Z07:00") {
			parsed, err = time.Parse(layout, value)
		} else {
			parsed, err = time.ParseInLocation(layout, value, time.Local)
		}
		if err == nil {
			return parsed.UTC(), nil
		}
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
