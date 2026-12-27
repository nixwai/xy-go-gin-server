package ginext

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	isoJSWhitespace = `\x09\x0A\x0B\x0C\x0D\x20\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`
	isoMonth        = `(?:0[1-9]|1[0-2])`
	isoDay          = `(?:[12]\d|0[1-9]|3[01])`
	isoWeek         = `W(?:[0-4]\d|5[0-3])(?:-?[1-7])?`
	isoOrdinal      = `(?:00[1-9]|0[1-9]\d|[12]\d{2}|3(?:[0-5]\d|6[1-6]))`
	isoDateHyphen   = `-(?:` + isoMonth + `(?:-` + isoDay + `)?|` + isoWeek + `|` + isoOrdinal + `)`
	isoDateCompact  = `(?:` + isoMonth + `(?:` + isoDay + `)?|` + isoWeek + `|` + isoOrdinal + `)`
	isoTimeCore     = `(?:` + `(?:[01]\d|2[0-3])(?:(?::[0-5]\d)(?::[0-5]\d)?|(?:[0-5]\d)(?:[0-5]\d)?)?(?:[\.,]\d+)?` + `|24:?00(?:[0-5]\d)?(?:[\.,]\d+)?)`
	isoTimezone     = `(?:[zZ]|[+-](?:[01]\d|2[0-3]):?(?:[0-5]\d)?)`
	isoTimeSuffix   = `(?:[T` + isoJSWhitespace + `](?:` + isoTimeCore + `)?` + isoTimezone + `?)?`
)

var (
	iso8601Pattern            = regexp.MustCompile(`^[+-]?\d{4}(?:(?:` + isoDateHyphen + `|` + isoDateCompact + `)` + isoTimeSuffix + `)?$`)
	isoOrdinalPattern         = regexp.MustCompile(`^(\d{4})-?(\d{3})(?:[ T]|$)`)
	isoDatePartsPattern       = regexp.MustCompile(`(\d{4})-?(\d{0,2})-?(\d*)`)
	isoDateOnlyPattern        = regexp.MustCompile(`^([+-]?)(\d{4})(?:-(\d{2}))?(?:-(\d{2}))?$`)
	isoOrdinalDateOnlyPattern = regexp.MustCompile(`^(\d{4})-(\d{3})$`)
	isoDateTimePattern        = regexp.MustCompile(`^(\d{4})-(\d{2})(?:-(\d{2}))?[T` + isoJSWhitespace + `](.+)$`)
	isoTimePattern            = regexp.MustCompile(`^(\d{2}):(\d{2})(?::(\d{2})(?:\.(\d+))?)?([zZ]|[+-]\d{2}:?\d{2})?$`)
)

// ValidateISO8601 mirrors validator.js isISO8601 as used by Nest class-validator.
func ValidateISO8601(value string, strict bool) bool {
	if !iso8601Pattern.MatchString(value) || hasRejectedCompactYearMonth(value) {
		return false
	}
	if !strict {
		return true
	}
	return validISODate(value)
}

func hasRejectedCompactYearMonth(value string) bool {
	index := 0
	if len(value) > 0 && (value[0] == '+' || value[0] == '-') {
		index = 1
	}
	if len(value) < index+6 {
		return false
	}
	for i := index; i < index+4; i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	if value[index+4] < '0' || value[index+4] > '9' || value[index+5] < '0' || value[index+5] > '9' {
		return false
	}
	if len(value) == index+6 {
		return true
	}
	next := value[index+6]
	return !(next >= 'A' && next <= 'Z' || next >= 'a' && next <= 'z' || next >= '0' && next <= '9' || next == '_')
}

func validISODate(value string) bool {
	if match := isoOrdinalPattern.FindStringSubmatch(value); match != nil {
		year, _ := strconv.Atoi(match[1])
		day, _ := strconv.Atoi(match[2])
		if year%4 == 0 && year%100 != 0 || year%400 == 0 {
			return day <= 366
		}
		return day <= 365
	}
	match := isoDatePartsPattern.FindStringSubmatch(value)
	if match == nil {
		return true
	}
	year, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	day, _ := strconv.Atoi(match[3])
	if month == 0 || day == 0 {
		return true
	}
	parsed := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return parsed.Year() == year && int(parsed.Month()) == month && parsed.Day() == day
}

// ParseISO8601 parses validator-accepted forms that JavaScript Date can normalize.
func ParseISO8601(value string) (time.Time, error) {
	if !ValidateISO8601(value, false) {
		return time.Time{}, errors.New("时间格式无效")
	}
	parsed, ok := parseISO8601Date(value)
	if !ok {
		return time.Time{}, errors.New("时间格式无效")
	}
	return parsed, nil
}

// ParseISO8601Lenient reports whether JavaScript Date can normalize a validator-accepted value.
func ParseISO8601Lenient(value string) (time.Time, bool) {
	if !ValidateISO8601(value, false) {
		return time.Time{}, false
	}
	return parseISO8601Date(value)
}

func parseISO8601Date(value string) (time.Time, bool) {
	if strings.HasSuffix(value, "T") {
		return time.Time{}, false
	}
	if match := isoDateTimePattern.FindStringSubmatch(value); match != nil {
		year, _ := strconv.Atoi(match[1])
		month, _ := strconv.Atoi(match[2])
		day := 1
		if match[3] != "" {
			day, _ = strconv.Atoi(match[3])
		}
		timeMatch := isoTimePattern.FindStringSubmatch(match[4])
		if timeMatch == nil {
			return time.Time{}, false
		}
		hour, _ := strconv.Atoi(timeMatch[1])
		minute, _ := strconv.Atoi(timeMatch[2])
		second := 0
		if timeMatch[3] != "" {
			second, _ = strconv.Atoi(timeMatch[3])
		}
		millisecond := parseMilliseconds(timeMatch[4])
		originalHour := hour
		if hour == 24 {
			if minute != 0 || second != 0 || millisecond != 0 {
				return time.Time{}, false
			}
			hour = 0
		}
		location := time.Local
		offsetSeconds := 0
		if timezone := timeMatch[5]; timezone != "" {
			if timezone == "Z" || timezone == "z" {
				location = time.UTC
			} else {
				sign := 1
				if timezone[0] == '-' {
					sign = -1
				}
				digits := strings.ReplaceAll(timezone[1:], ":", "")
				hours, _ := strconv.Atoi(digits[:2])
				minutes, _ := strconv.Atoi(digits[2:4])
				if hours > 23 || minutes > 59 {
					return time.Time{}, false
				}
				offsetSeconds = sign * (hours*3600 + minutes*60)
				location = time.FixedZone("", offsetSeconds)
			}
		}
		if originalHour == 24 {
			parsed := time.Date(year, time.Month(month), day+1, 0, minute, second, millisecond*int(time.Millisecond), location)
			return parsed.UTC(), true
		}
		parsed := time.Date(year, time.Month(month), day, hour, minute, second, millisecond*int(time.Millisecond), location)
		return parsed.UTC(), true
	}
	trimmed := value
	hadTrailingSpace := false
	runes := []rune(trimmed)
	if len(runes) > 1 && isJSWhitespaceRune(runes[len(runes)-1]) {
		hadTrailingSpace = true
		trimmed = strings.TrimSuffix(trimmed, string(runes[len(runes)-1]))
	}
	if match := isoOrdinalDateOnlyPattern.FindStringSubmatch(trimmed); match != nil {
		// V8 Date interprets validator-accepted YYYY-DDD date-only forms as month 001..012.
		day, _ := strconv.Atoi(match[2])
		if day < 1 || day > 12 {
			return time.Time{}, false
		}
		year, _ := strconv.Atoi(match[1])
		return time.Date(year, time.Month(day), 1, 0, 0, 0, 0, time.Local).UTC(), true
	}
	match := isoDateOnlyPattern.FindStringSubmatch(trimmed)
	if match == nil {
		return time.Time{}, false
	}
	if match[1] != "" && hadTrailingSpace {
		return time.Time{}, false
	}
	year, _ := strconv.Atoi(match[2])
	month := 1
	day := 1
	if match[3] != "" {
		month, _ = strconv.Atoi(match[3])
	}
	if match[4] != "" {
		day, _ = strconv.Atoi(match[4])
	}
	location := time.UTC
	if match[1] != "" || hadTrailingSpace {
		location = time.Local
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, location).UTC(), true
}

func parseMilliseconds(value string) int {
	if value == "" {
		return 0
	}
	if len(value) > 3 {
		value = value[:3]
	}
	for len(value) < 3 {
		value += "0"
	}
	millisecond, _ := strconv.Atoi(value)
	return millisecond
}

// AssertDateRange rejects a range whose start is later than its end.
func AssertDateRange(from, to string) error {
	if from == "" || to == "" {
		return nil
	}
	start, startOK := ParseISO8601Lenient(from)
	end, endOK := ParseISO8601Lenient(to)
	if !startOK || !endOK {
		return nil
	}
	if start.After(end) {
		return errors.New("开始时间不能晚于结束时间")
	}
	return nil
}
