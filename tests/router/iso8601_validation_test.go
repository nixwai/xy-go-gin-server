package router_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/module/article"
	"github.com/nixwai/xy-go-gin-server/app/module/articlecategory"
	"github.com/nixwai/xy-go-gin-server/app/module/audit"
	"github.com/nixwai/xy-go-gin-server/app/module/user"
)

// TestISO8601ValidationAndRangeMatchNest 验证文章严格 ISO 校验拒绝 2025-02-29 等无效日历日期而审计宽松校验接受，并验证非法格式、反向范围消息“开始时间不能晚于结束时间”、24:00 进位、纳秒截断至毫秒、序数日期按月份解析及 JS Date 拒绝的形式。
func TestISO8601ValidationAndRangeMatchNest(t *testing.T) {
	for _, value := range []string{
		"2025-01-02",
		"2025-01T03:04:05Z",
		"2025-01-02T03:04",
		"2025-01-02 03:04:05",
		"2025-01-02T03:04:05.123Z",
		"2025-01-02T03:04:05.123+08:00",
		"2025-01-02T03:04:05.123+0800",
		"2025-W01",
		"2025-001",
		"20250102",
		"2025-01-02T030405",
		"2025-01-02T03:04:05+08",
		"2025-01-02T24:00",
		"2025-01-02T",
		"2025-01-02 ",
	} {
		t.Run("accept "+value, func(t *testing.T) {
			query := &article.ArticleQuery{}
			if got := queryBindingMessage(t, "publishedFrom="+url.QueryEscape(value), query); got != "" {
				t.Fatalf("value %q rejected: %s", value, got)
			}
			if err := query.Validate(); err != nil {
				t.Fatalf("value %q rejected by module validation: %v", value, err)
			}
		})
	}
	for _, value := range []string{
		"2025-13-01",
		"2025-01-02T24:00:00",
		"2025-01-02T03:04:05+24:00",
		"2025-01-02T03:04:05.123+08:0",
		"202501",
		" 2025-01-02",
	} {
		t.Run("reject "+value, func(t *testing.T) {
			if got := queryBindingMessage(t, "publishedFrom="+url.QueryEscape(value), &article.ArticleQuery{}); got != "发布开始时间格式无效" {
				t.Fatalf("value %q message=%q", value, got)
			}
		})
	}
	if got := queryBindingMessage(t, "publishedFrom=2025-02-29", &article.ArticleQuery{}); got != "发布开始时间格式无效" {
		t.Fatalf("strict article ISO accepted invalid calendar date: %q", got)
	}
	if got := queryBindingMessage(t, "createdFrom=2025-02-29", &audit.ListQuery{}); got != "" {
		t.Fatalf("loose audit ISO rejected invalid calendar date: %q", got)
	}
	reversed := article.ArticleQuery{PublishedFrom: "2025-01-03", PublishedTo: "2025-01-02"}
	if err := reversed.Validate(); err == nil || !strings.Contains(err.Error(), "开始时间不能晚于结束时间") {
		t.Fatalf("reversed range error=%v", err)
	}
	weekRange := article.ArticleQuery{PublishedFrom: "2025-W01", PublishedTo: "2025-01-01"}
	if err := weekRange.Validate(); err != nil {
		t.Fatalf("validator-accepted week date must not fail range: %v", err)
	}
	if err := ginext.AssertDateRange("2025-W01", "2025-01-01"); err != nil {
		t.Fatalf("AssertDateRange week date: %v", err)
	}
	if err := ginext.AssertDateRange("2025-01-03", "2025-01-02"); err == nil {
		t.Fatal("reversed date range was accepted")
	}
	dateOnly, err := ginext.ParseISO8601("2025-01-02")
	if err != nil || dateOnly.Location() != time.UTC || dateOnly.Hour() != 0 {
		t.Fatalf("date-only parse = %v, %v", dateOnly, err)
	}
	midnight, err := ginext.ParseISO8601("2025-01-02T24:00Z")
	if err != nil || ginext.Time(midnight) != "2025-01-03T00:00:00.000Z" {
		t.Fatalf("24:00 parse = %v, %v", midnight, err)
	}
	truncated, err := ginext.ParseISO8601("2025-01-02T03:04:05.999999999Z")
	if err != nil || truncated.Nanosecond() != 999000000 {
		t.Fatalf("nanosecond truncation = %v, %v", truncated, err)
	}
	if _, err := ginext.ParseISO8601("2025-01-02T03:04:05+08"); err == nil {
		t.Fatal("JS-invalid offset without minutes must not normalize")
	}
	for _, test := range []struct {
		value string
		want  time.Time
	}{
		{"2025-001", time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local).UTC()},
		{"2025-002", time.Date(2025, 2, 1, 0, 0, 0, 0, time.Local).UTC()},
		{"2025-012", time.Date(2025, 12, 1, 0, 0, 0, 0, time.Local).UTC()},
	} {
		got, err := ginext.ParseISO8601(test.value)
		if err != nil || !got.Equal(test.want) {
			t.Fatalf("ParseISO8601(%q)=%v, %v; want %v", test.value, got, err, test.want)
		}
	}
	for _, value := range []string{"2025-013", "2025-032", "20250102", "2025-W01", "2025-01-02T030405"} {
		if _, err := ginext.ParseISO8601(value); err == nil {
			t.Fatalf("JS-invalid validator form %q unexpectedly normalized", value)
		}
	}
}

// TestISO8601ValidatorMatrixMatchesNest 验证 ISO 8601 strict/loose 校验矩阵：strict 额外拒绝 2025-366、2025-02-29、2025-02-30 等无效日历日期而 loose 接受，并按共同语法接受或拒绝周、序数、24:00、时区偏移、单尾随空格、逗号小数与紧凑时间形式。
func TestISO8601ValidatorMatrixMatchesNest(t *testing.T) {
	cases := []struct {
		value  string
		strict bool
		loose  bool
	}{
		{"2025", true, true},
		{"202501", false, false},
		{"2025-01", true, true},
		{"20250102", true, true},
		{"2025-0102", false, false},
		{"202501-02", false, false},
		{"2025-01-02", true, true},
		{"2025-1-2", false, false},
		{"2025W01", true, true},
		{"2025-W01", true, true},
		{"2025W011", true, true},
		{"2025-W01-1", true, true},
		{"2025-001", true, true},
		{"2025001", true, true},
		{"2025-366", false, true},
		{"2024-366", true, true},
		{"2025-367", false, false},
		{"2025-01-02T03", true, true},
		{"2025-01-02T0304", true, true},
		{"2025-01-02T03:04", true, true},
		{"2025-01-02T030405", true, true},
		{"2025-01-02T03:0405", false, false},
		{"2025-01-02T0304:05", false, false},
		{"2025-01-02T03:04:05", true, true},
		{"2025-01-02T030405.123", true, true},
		{"2025-01-02T03:04:05.123", true, true},
		{"2025-01-02T2400", true, true},
		{"2025-01-02T24:00", true, true},
		{"2025-01-02T240000", true, true},
		{"2025-01-02T24:00:00", false, false},
		{"2025-01-02T03:04:05+08", true, true},
		{"2025-01-02T03:04:05+0800", true, true},
		{"2025-01-02T03:04:05+08:00", true, true},
		{"2025-01-02T03:04:05+08:", true, true},
		{"2025-01-02T03:04:05+08:0", false, false},
		{"2025-01-02T03:04:05+080", false, false},
		{"2025-01-02T03:04:05+24:00", false, false},
		{"2025-01-02T03:04:05+23:59", true, true},
		{"2025-01-02T03:04:05+08:60", false, false},
		{"2025-02-29", false, true},
		{"2024-02-29", true, true},
		{"2025-02-30", false, true},
		{"2025-13-01", false, false},
		{"2025-00-01", false, false},
		{"2025-01-00", false, false},
		{"+2025-01-02", true, true},
		{"-2025-01-02", true, true},
		{"2025-01-02T", true, true},
		{"2025-01-02 ", true, true},
		{"2025-01-02  ", false, false},
		{" 2025-01-02", false, false},
		{"2025-01-02t03:04:05", false, false},
		{"2025-01-02T03:04:05.123+08:00", true, true},
		{"2025-01-02T03:04:05,123Z", true, true},
		{"2025-01-02T03:04:05.123z", true, true},
		{"2025-01-02T24:00Z", true, true},
		{"2025-01-02T2400Z", true, true},
		{"2025-01-02T2400.123", true, true},
		{"2025-01-02T24:00.123", true, true},
		{"2025-01-02T03:04.123", true, true},
		{"2025-01-02T03.123", true, true},
		{"2025-01-02T03:04.123:05", false, false},
		{"2025-01-02T03.123:04", false, false},
		{"2025-01-02T03:04.12305", true, true},
		{"2025-01-02T03:04:05.", false, false},
		{"2025-01-02T03:04:05,", false, false},
		{"2025-01-02 03:04:05", true, true},
		{"2025-01-02\t03:04:05", true, true},
	}
	for _, test := range cases {
		if got := ginext.ValidateISO8601(test.value, true); got != test.strict {
			t.Errorf("strict ValidateISO8601(%q)=%v, want %v", test.value, got, test.strict)
		}
		if got := ginext.ValidateISO8601(test.value, false); got != test.loose {
			t.Errorf("loose ValidateISO8601(%q)=%v, want %v", test.value, got, test.loose)
		}
	}
}

// TestURLValidatorMatchesNest 验证 URL 校验接受 HTTP(S) 域名、IPv4/IPv6、用户信息、可选端口、Unicode/punycode 主机及空端口或省略双斜杠等宽松形式，并拒绝单标签主机、非法域名/IP、1–65535 外或非数字端口、空白、非 HTTP(S) 协议及路径空格。
func TestURLValidatorMatchesNest(t *testing.T) {
	valid := []string{
		"http://example.com",
		"https://example.com/path?x=1#f",
		"http://127.0.0.1",
		"http://[::1]",
		"http://example.com:8080",
		"http://user:pass@example.com",
		"http://user@example.com",
		"http://example.com/",
		"http://example.com:",
		"http://example.com:65535",
		"http://example.com/%zz",
		"http:example.com",
		"http://[2001:db8::1]",
		"http://[2001:db8::1]:8080",
		"https://例子.测试",
		"http://例子.测试",
		"http://xn--fsqu00a.xn--0zwm56d",
		"http://:pass@example.com",
		"http://example.com?x=1",
		"http://example.com#f",
		"HTTP://EXAMPLE.COM",
		"https://example.com:443/path",
		"http://a.b.c.d.e.com",
		"http://example.com/%E4%B8%AD",
	}
	for _, value := range valid {
		t.Run("valid "+value, func(t *testing.T) {
			if got := jsonBindingMessage(t, `{"id":"1","avatarUrl":`+strconv.Quote(value)+`}`, &user.UpdateRequest{}); got != "" {
				t.Fatalf("URL %q rejected: %s", value, got)
			}
		})
	}
	invalid := []string{
		"http://localhost",
		"http://example.com.",
		"http://example.com:0",
		"http://example.com:65536",
		"http://example.com:abc",
		"http://example.com/a b",
		"http://example.com\n",
		"http://",
		"http://?",
		"ftp://example.com",
		"javascript:alert(1)",
		"//example.com",
		"example.com",
		"http:/example.com",
		"http://exa_mple.com",
		"http://-example.com",
		"http://example-.com",
		"http://example",
		"http://example.c",
		"http://example.123",
		"http://123.456.789.0",
		"http://01.2.3.4",
		"http://[::1]:99999",
		"http://user:pa:ss@example.com",
		"http://@example.com",
		"mailto:user@example.com",
		"http://a..b.com",
		"http://.example.com",
		"http://example.com..",
		"http://exa%20mple.com",
	}
	for _, value := range invalid {
		t.Run("invalid "+value, func(t *testing.T) {
			if got := jsonBindingMessage(t, `{"id":"1","avatarUrl":`+strconv.Quote(value)+`}`, &user.UpdateRequest{}); got != "头像地址必须是合法的 HTTP(S) URL" {
				t.Fatalf("URL %q message=%q", value, got)
			}
		})
	}
}

// TestISO8601RareNormalizationMatchesV8Date 验证 ParseISO8601Lenient 拒绝 V8 Date 不接受的周、序数、紧凑日期/时间、尾随 T、未完整时间、无分钟偏移和 24:00:01，并将年月时间、24:00 进位、毫秒截断、溢出日历日期（2025-02-29/30）及偏移规范化为预期 UTC 时间。
func TestISO8601RareNormalizationMatchesV8Date(t *testing.T) {
	for _, value := range []string{
		"2025-366", "2025-W01-7", "2025-W01", "2025-01-02T", "2025-01-02T03",
		"2025-01-02T03:04:05+08", "2025-01-02T24:00:01Z", "20250102", "2025-01-02T030405",
	} {
		if parsed, ok := ginext.ParseISO8601Lenient(value); ok {
			t.Fatalf("V8-invalid ISO %q normalized to %v", value, parsed)
		}
	}
	valid := []struct {
		value string
		want  string
	}{
		{"2025-01T03:04:05Z", "2025-01-01T03:04:05.000Z"},
		{"2025-01T24:00Z", "2025-01-02T00:00:00.000Z"},
		{"2025-01T03:04:05.123456Z", "2025-01-01T03:04:05.123Z"},
		{"2025-01T03:04:05+0800", "2024-12-31T19:04:05.000Z"},
		{"2025-02-29", "2025-03-01T00:00:00.000Z"},
		{"2025-02-30", "2025-03-02T00:00:00.000Z"},
		{"2025-01-02T24:00Z", "2025-01-03T00:00:00.000Z"},
		{"2025-01-02T03:04:05.123456Z", "2025-01-02T03:04:05.123Z"},
		{"2025-01-02T03:04:05+0800", "2025-01-01T19:04:05.000Z"},
		{"2025-01-02T03:04:05+23:59", "2025-01-01T03:05:05.000Z"},
	}
	for _, test := range valid {
		parsed, ok := ginext.ParseISO8601Lenient(test.value)
		if !ok || ginext.Time(parsed) != test.want {
			t.Fatalf("ParseISO8601Lenient(%q)=%v, ok=%v; want %s", test.value, parsed, ok, test.want)
		}
	}
}

// TestISO8601YearMonthDateTimeRangeMatchesV8Date 验证年月时间按当月 1 日解析、无时区时使用本地时区，反向范围在 AssertDateRange 及文章和分类查询中均被拒绝（后两者返回“开始时间不能晚于结束时间”），并拒绝 V8 Date 不接受的年月时间形式。
func TestISO8601YearMonthDateTimeRangeMatchesV8Date(t *testing.T) {
	from := "2025-01T03:04:05Z"
	to := "2024-12-31T23:59:59Z"
	parsedFrom, err := ginext.ParseISO8601(from)
	if err != nil || ginext.Time(parsedFrom) != "2025-01-01T03:04:05.000Z" {
		t.Fatalf("ParseISO8601(%q)=%v, %v", from, parsedFrom, err)
	}
	local, err := ginext.ParseISO8601("2025-01T03:04:05")
	wantLocal := time.Date(2025, 1, 1, 3, 4, 5, 0, time.Local).UTC()
	if err != nil || !local.Equal(wantLocal) {
		t.Fatalf("ParseISO8601 local year-month=%v, %v; want %v", local, err, wantLocal)
	}
	if err := ginext.AssertDateRange(from, to); err == nil {
		t.Fatalf("reversed year-month range %q..%q was accepted", from, to)
	}
	for _, query := range []struct {
		name string
		err  error
	}{
		{"article", (article.ArticleQuery{PublishedFrom: from, PublishedTo: to}).Validate()},
		{"category", (articlecategory.CategoryQuery{CreatedFrom: from, CreatedTo: to}).Validate()},
	} {
		if query.err == nil || !strings.Contains(query.err.Error(), "开始时间不能晚于结束时间") {
			t.Fatalf("%s reversed year-month range error=%v", query.name, query.err)
		}
	}
	for _, value := range []string{"2025-01T", "2025-01T03Z", "2025-01T03:04:05+08", "2025-01T24:00:01Z", "202501T03:04:05Z"} {
		if parsed, ok := ginext.ParseISO8601Lenient(value); ok {
			t.Fatalf("V8-invalid year-month ISO %q normalized to %v", value, parsed)
		}
	}
}
