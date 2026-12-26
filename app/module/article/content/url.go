package content

import (
	"encoding/hex"
	"net/url"
	"path"
	"strconv"
	"strings"
)

const articleImagePath = "/images/"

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
	value = strings.ReplaceAll(value, "\\", "/")
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return articleURL{}, false
	}
	scheme := strings.ToLower(value[:colon])
	if scheme != "http" && scheme != "https" || !articleSchemePattern.MatchString(value[:colon]) {
		return articleURL{}, false
	}
	rest := strings.TrimLeft(value[colon+1:], "/")
	if rest == "" {
		return articleURL{}, false
	}
	authority := rest
	pathAndSuffix := ""
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		authority = rest[:slash]
		pathAndSuffix = rest[slash:]
	}
	userInfo := ""
	hostPort := authority
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		userInfo = authority[:at]
		hostPort = authority[at+1:]
	}
	if hostPort == "" {
		return articleURL{}, false
	}
	host := hostPort
	port := ""
	if strings.HasPrefix(hostPort, "[") {
		close := strings.IndexByte(hostPort, ']')
		if close < 0 {
			return articleURL{}, false
		}
		host = hostPort[:close+1]
		suffix := hostPort[close+1:]
		if suffix != "" {
			if suffix[0] != ':' || !allDigits(suffix[1:]) {
				return articleURL{}, false
			}
			port = suffix[1:]
		}
	} else if colon := strings.LastIndexByte(hostPort, ':'); colon >= 0 {
		host = hostPort[:colon]
		port = hostPort[colon+1:]
		if !allDigits(port) {
			return articleURL{}, false
		}
	}
	host = strings.ToLower(host)
	if host == "" || strings.ContainsAny(host, " \t\r\n<>\"'`{}|^?#") {
		return articleURL{}, false
	}
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number > 65535 {
			return articleURL{}, false
		}
		if (scheme == "http" && number == 80) || (scheme == "https" && number == 443) {
			port = ""
		} else {
			port = strconv.Itoa(number)
		}
	}
	path := pathAndSuffix
	query := false
	fragment := false
	if hash := strings.IndexByte(path, '#'); hash >= 0 {
		fragment = path[hash+1:] != ""
		path = path[:hash]
	}
	if question := strings.IndexByte(path, '?'); question >= 0 {
		query = path[question+1:] != ""
		path = path[:question]
	}
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = normalizeWHATWGPath(path)
	if rejectQueryFragmentUserInfo && (query || fragment || userInfoNotBlank(userInfo)) {
		return articleURL{}, false
	}
	return articleURL{scheme: scheme, host: host, port: port, path: path, userInfo: userInfoNotBlank(userInfo), query: query, fragment: fragment}, true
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
	lower := strings.ToLower(value)
	if !strings.HasPrefix(lower, "http:") && !strings.HasPrefix(lower, "https:") {
		return false
	}
	rest := strings.ReplaceAll(value[strings.IndexByte(value, ':')+1:], "\\", "/")
	rest = strings.TrimLeft(rest, "/")
	if rest == "" {
		return false
	}
	authority := rest
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		authority = rest[:slash]
	}
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = authority[at+1:]
	}
	if authority == "" || strings.ContainsAny(authority, " \t\r\n<>\"'`{}|^?#") {
		return false
	}
	if strings.HasPrefix(authority, "[") {
		close := strings.IndexByte(authority, ']')
		return close > 1
	}
	host := authority
	if colon := strings.LastIndexByte(authority, ':'); colon >= 0 {
		host = authority[:colon]
		if !allDigits(authority[colon+1:]) {
			return false
		}
	}
	return host != ""
}
