package content

import (
	"encoding/hex"
	"net/netip"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

const articleImagePath = "/images/"

var articleIDNAProfile = idna.New(
	idna.MapForLookup(),
	idna.StrictDomainName(false),
	idna.CheckHyphens(false),
	idna.CheckJoiners(true),
	idna.BidiRule(),
	idna.VerifyDNSLength(false),
)

// PublicHTML converts stored image paths into public URLs for private readers.
func PublicHTML(body, imagePrefix string) string {
	if !strings.Contains(body, articleImagePath) {
		return body
	}
	return sanitizeArticleHTML(body, imagePrefix, false, false)
}

// ClientHTML converts stored article markup for anonymous readers.
func ClientHTML(body, imagePrefix string) string {
	return sanitizeArticleHTML(body, imagePrefix, true, false)
}

// PublicImageURL converts a stored article image path into a public URL.
func PublicImageURL(storagePath, imagePrefix string) string {
	if storagePath == "" {
		return ""
	}
	if strings.HasPrefix(storagePath, articleImagePath) {
		return imagePrefix + strings.TrimPrefix(storagePath, articleImagePath)
	}
	return imagePrefix + strings.TrimPrefix(storagePath, "/")
}

type articleURL struct {
	scheme   string
	host     string
	port     string
	path     string
	userInfo bool
	query    bool
	fragment bool
}

func toArticleImageStoragePath(value, imagePrefix string) (string, bool) {
	if isRelativeImagePrefix(imagePrefix) {
		return localArticleImagePath(value)
	}
	image, ok := parseArticleURL(value, true)
	if !ok {
		return "", false
	}
	prefix, ok := parseArticleURL(imagePrefix, false)
	if !ok {
		return "", false
	}
	if image.scheme != prefix.scheme || image.host != prefix.host || image.port != prefix.port {
		return "", false
	}
	if image.userInfo || image.query || image.fragment {
		return "", false
	}
	if !strings.HasPrefix(image.path, prefix.path) || len(image.path) <= len(prefix.path) {
		return "", false
	}
	return articleImagePath + image.path[len(prefix.path):], true
}

func isRelativeImagePrefix(imagePrefix string) bool {
	return strings.HasPrefix(imagePrefix, "/") && !strings.HasPrefix(imagePrefix, "//")
}

// localArticleImagePath keeps development local-storage URLs relative while rejecting traversal.
func localArticleImagePath(value string) (string, bool) {
	if !strings.HasPrefix(value, articleImagePath) || strings.ContainsAny(value, "?#") {
		return "", false
	}
	if decoded, err := url.PathUnescape(value); err == nil {
		cleanedDecoded := path.Clean(decoded)
		if !strings.HasPrefix(cleanedDecoded, articleImagePath) || cleanedDecoded == strings.TrimSuffix(articleImagePath, "/") {
			return "", false
		}
	}
	normalized := normalizeWHATWGPath(value)
	if !strings.HasPrefix(normalized, articleImagePath) || normalized == strings.TrimSuffix(articleImagePath, "/") {
		return "", false
	}
	return normalized, true
}

func parseArticleURL(value string, rejectQueryFragmentUserInfo bool) (articleURL, bool) {
	normalized, ok := normalizeArticleURLForParse(value)
	if !ok {
		return articleURL{}, false
	}
	parsed, err := url.Parse(normalized)
	if err != nil || parsed.Host == "" {
		return articleURL{}, false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return articleURL{}, false
	}
	host, ok := canonicalArticleHost(parsed.Hostname())
	if !ok {
		return articleURL{}, false
	}
	port, ok := canonicalArticlePort(scheme, parsed.Port())
	if !ok {
		return articleURL{}, false
	}
	pathValue := restoreArticleInvalidPercents(parsed.EscapedPath())
	if pathValue == "" {
		pathValue = "/"
	}
	pathValue = normalizeWHATWGPath(pathValue)
	query := parsed.RawQuery != ""
	fragment := parsed.Fragment != ""
	userInfo := userInfoPresent(parsed)
	if rejectQueryFragmentUserInfo && (query || fragment || userInfo) {
		return articleURL{}, false
	}
	return articleURL{scheme: scheme, host: host, port: port, path: pathValue, userInfo: userInfo, query: query, fragment: fragment}, true
}

func normalizeSpecialHTTPURL(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return value
	}
	scheme := strings.ToLower(value[:colon])
	if scheme != "http" && scheme != "https" {
		return value
	}
	rest := strings.TrimLeft(value[colon+1:], "/")
	if rest == "" {
		return value
	}
	return scheme + "://" + rest
}

const invalidArticlePercentSentinel = "\uE000"

func normalizeArticleURLForParse(value string) (string, bool) {
	value = stripArticleURLASCIIWhitespace(value)
	value = normalizeSpecialHTTPURL(value)
	schemeEnd := strings.Index(value, "://")
	if schemeEnd <= 0 {
		return "", false
	}
	scheme := strings.ToLower(value[:schemeEnd])
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	authorityStart := schemeEnd + 3
	authorityEnd := len(value)
	for index := authorityStart; index < len(value); index++ {
		if value[index] == '/' || value[index] == '?' || value[index] == '#' {
			authorityEnd = index
			break
		}
	}
	authority := value[authorityStart:authorityEnd]
	if authority == "" {
		return "", false
	}
	userinfo := ""
	hostport := authority
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		userinfo = authority[:at+1]
		hostport = authority[at+1:]
	}
	if hostport == "" {
		return "", false
	}
	canonicalHost := ""
	bracketed := false
	portRaw := ""
	if hostport[0] == '[' {
		bracketed = true
		closeIndex := strings.IndexByte(hostport, ']')
		if closeIndex < 0 || closeIndex == 1 {
			return "", false
		}
		rest := hostport[closeIndex+1:]
		if rest != "" {
			if rest[0] != ':' {
				return "", false
			}
			portRaw = rest[1:]
		}
		host, ok := canonicalArticleHost(hostport[1:closeIndex])
		if !ok {
			return "", false
		}
		canonicalHost = host
	} else {
		hostRaw := hostport
		if colon := strings.IndexByte(hostport, ':'); colon >= 0 {
			hostRaw = hostport[:colon]
			portRaw = hostport[colon+1:]
		}
		if strings.Contains(hostRaw, ":") {
			return "", false
		}
		decoded, err := url.PathUnescape(hostRaw)
		if err != nil || !utf8.ValidString(decoded) {
			return "", false
		}
		host, ok := canonicalArticleHost(decoded)
		if !ok {
			return "", false
		}
		canonicalHost = host
	}
	port, ok := canonicalArticlePort(scheme, portRaw)
	if !ok {
		return "", false
	}
	var builder strings.Builder
	builder.Grow(len(value) + 8)
	builder.WriteString(scheme)
	builder.WriteString("://")
	builder.WriteString(userinfo)
	if bracketed {
		builder.WriteByte('[')
		builder.WriteString(canonicalHost)
		builder.WriteByte(']')
	} else {
		builder.WriteString(canonicalHost)
	}
	if port != "" {
		builder.WriteByte(':')
		builder.WriteString(port)
	}
	builder.WriteString(replaceInvalidPercents(value[authorityEnd:]))
	return builder.String(), true
}

func stripArticleURLASCIIWhitespace(value string) string {
	if !strings.ContainsAny(value, "\t\n\r") {
		return value
	}
	return strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\n', '\r':
			return -1
		default:
			return r
		}
	}, value)
}

func replaceInvalidPercents(value string) string {
	if !strings.Contains(value, "%") {
		return value
	}
	var builder strings.Builder
	builder.Grow(len(value) + 8)
	for index := 0; index < len(value); index++ {
		if value[index] == '%' && !(index+2 < len(value) && isHexDigit(value[index+1]) && isHexDigit(value[index+2])) {
			builder.WriteString(invalidArticlePercentSentinel)
			continue
		}
		builder.WriteByte(value[index])
	}
	return builder.String()
}

func restoreArticleInvalidPercents(value string) string {
	return strings.ReplaceAll(value, "%EE%80%80", "%")
}

func isHexDigit(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F'
}

func canonicalArticleHost(host string) (string, bool) {
	if host == "" {
		return "", false
	}
	if strings.Contains(host, ":") {
		address, err := netip.ParseAddr(host)
		if err != nil || address.Zone() != "" {
			return "", false
		}
		return strings.ToLower(address.String()), true
	}
	if hasUnsafeURLHostRune(host) {
		return "", false
	}
	if isASCIIHost(host) {
		return strings.ToLower(host), true
	}
	ascii, err := articleIDNAProfile.ToASCII(host)
	if err != nil || ascii == "" || hasUnsafeURLHostRune(ascii) {
		return "", false
	}
	return strings.ToLower(ascii), true
}

func isASCIIHost(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] >= 0x80 {
			return false
		}
	}
	return true
}

func hasUnsafeURLHostRune(value string) bool {
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return true
		}
		switch r {
		case '<', '>', '"', '\'', '\x60', '{', '}', '|', '^', '?', '#', '/', '\\', ':', '@', '[', ']', '%':
			return true
		}
	}
	return false
}

func canonicalArticlePort(scheme, port string) (string, bool) {
	if port == "" {
		return "", true
	}
	if !allDigits(port) {
		return "", false
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 0 || number > 65535 {
		return "", false
	}
	if scheme == "https" && number == 443 || scheme == "http" && number == 80 {
		return "", true
	}
	return strconv.Itoa(number), true
}

func userInfoPresent(value *url.URL) bool {
	if value.User == nil {
		return false
	}
	if value.User.Username() != "" {
		return true
	}
	password, hasPassword := value.User.Password()
	return hasPassword && password != ""
}

func userInfoNotBlank(value string) bool {
	return value != "" && value != ":"
}

func normalizeWHATWGPath(value string) string {
	var encoded strings.Builder
	for _, r := range value {
		if r == '/' || r == '%' || isWHATWGPathRune(r) {
			encoded.WriteRune(r)
			continue
		}
		for _, b := range []byte(string(r)) {
			encoded.WriteByte('%')
			encoded.WriteString(strings.ToUpper(hex.EncodeToString([]byte{b})))
		}
	}
	segments := strings.Split(encoded.String(), "/")
	out := make([]string, 0, len(segments))
	trailingDot := false
	for index, segment := range segments {
		if index == 0 && segment == "" {
			out = append(out, "")
			continue
		}
		lower := strings.ToLower(segment)
		switch lower {
		case ".", "%2e":
			trailingDot = index == len(segments)-1
			continue
		case "..", ".%2e", "%2e.", "%2e%2e":
			trailingDot = index == len(segments)-1
			if len(out) > 1 {
				out = out[:len(out)-1]
			}
			continue
		}
		out = append(out, segment)
	}
	result := strings.Join(out, "/")
	if result == "" {
		result = "/"
	}
	if !strings.HasPrefix(result, "/") {
		result = "/" + result
	}
	if (strings.HasSuffix(encoded.String(), "/") || trailingDot) && !strings.HasSuffix(result, "/") {
		result += "/"
	}
	return result
}

func isWHATWGPathRune(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return true
	}
	switch r {
	case '-', '.', '_', '~', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '@':
		return true
	}
	return false
}

func allDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

func validClientHTTPURL(value string) bool {
	_, ok := parseArticleURL(value, false)
	return ok
}
