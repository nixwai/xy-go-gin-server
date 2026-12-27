package ginext

import (
	"net"
	"regexp"
	"strings"
)

var (
	urlProtocolPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	ipv4Pattern        = regexp.MustCompile(`^(?:[0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])(?:\.(?:[0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])){3}$`)
	wrappedIPv6Pattern = regexp.MustCompile(`^\[([^\]]+)\](?::([0-9]+))?$`)
	validAuthPattern   = regexp.MustCompile(`^[A-Za-z0-9\-_.%:]*$`)
	encodedPartPattern = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)
)

// IsJSWhitespaceRune reports whether r is JavaScript String.prototype.trim whitespace.
func IsJSWhitespaceRune(r rune) bool { return isJSWhitespaceRune(r) }

func isJSWhitespaceRune(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00A0', '\u1680', '\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006', '\u2007', '\u2008', '\u2009', '\u200A', '\u2028', '\u2029', '\u202F', '\u205F', '\u3000', '\uFEFF':
		return true
	}
	return false
}

func isValidatorURL(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r == '<' || r == '>' || isJSWhitespaceRune(r) {
			return false
		}
	}
	if strings.HasPrefix(value, "mailto:") {
		return false
	}
	if UTF16Length(value) > 2084 {
		return false
	}
	if index := strings.IndexByte(value, '#'); index >= 0 {
		value = value[:index]
	}
	if index := strings.IndexByte(value, '?'); index >= 0 {
		value = value[:index]
	}
	match := urlProtocolPattern.FindString(value)
	if match == "" {
		return false
	}
	protocol := strings.ToLower(strings.TrimSuffix(match, ":"))
	if protocol != "http" && protocol != "https" {
		return false
	}
	afterColon := value[len(match):]
	startsSlashes := strings.HasPrefix(afterColon, "//")
	cleaned := afterColon
	if !startsSlashes {
		firstSlash := strings.IndexByte(afterColon, '/')
		beforeSlash := afterColon
		if firstSlash >= 0 {
			beforeSlash = afterColon[:firstSlash]
		}
		atPosition := strings.IndexByte(beforeSlash, '@')
		if atPosition >= 0 {
			beforeAt := beforeSlash[:atPosition]
			validAuth := validAuthPattern.MatchString(beforeAt)
			hasEncoded := encodedPartPattern.MatchString(beforeAt)
			if validAuth && !hasEncoded {
				return false
			}
		} else if len(afterColon) > 0 && afterColon[0] >= '0' && afterColon[0] <= '9' {
			return false
		}
	}
	if strings.HasPrefix(cleaned, "//") {
		cleaned = cleaned[2:]
	}
	if cleaned == "" {
		return false
	}
	if index := strings.IndexByte(cleaned, '/'); index >= 0 {
		cleaned = cleaned[:index]
	}
	hostname := cleaned
	parts := strings.Split(hostname, "@")
	if len(parts) > 1 {
		auth := parts[0]
		if auth == "" {
			return false
		}
		if strings.Count(auth, ":") > 1 {
			return false
		}
		user, password, found := strings.Cut(auth, ":")
		if found && user == "" && password == "" {
			return false
		}
		hostname = strings.Join(parts[1:], "@")
	}
	host := ""
	ipv6 := ""
	port := ""
	hasPort := false
	if match := wrappedIPv6Pattern.FindStringSubmatch(hostname); match != nil {
		ipv6 = match[1]
		port = match[2]
		hasPort = strings.Contains(hostname, "]:")
	} else {
		colonParts := strings.Split(hostname, ":")
		host = colonParts[0]
		if len(colonParts) > 1 {
			hasPort = true
			port = strings.Join(colonParts[1:], ":")
		}
	}
	if hasPort && port != "" {
		for _, char := range port {
			if char < '0' || char > '9' {
				return false
			}
		}
		number := 0
		for _, char := range port {
			number = number*10 + int(char-'0')
			if number > 65535 {
				return false
			}
		}
		if number <= 0 {
			return false
		}
	}
	if host == "" && ipv6 == "" {
		return false
	}
	if !isIPv4(host) && !isFQDN(host) && !(ipv6 != "" && isIPv6(ipv6)) {
		return false
	}
	return true
}

func isIPv4(value string) bool { return ipv4Pattern.MatchString(value) }

func isIPv6(value string) bool {
	address := value
	if zoneIndex := strings.IndexByte(value, '%'); zoneIndex >= 0 {
		address = value[:zoneIndex]
		zone := value[zoneIndex+1:]
		if zone == "" {
			return false
		}
		for index := 0; index < len(zone); index++ {
			char := zone[index]
			if (char >= '0' && char <= '9') || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || char == '.' {
				continue
			}
			return false
		}
	}
	return strings.Contains(address, ":") && net.ParseIP(address) != nil
}

func isFQDN(value string) bool {
	if value == "" || strings.HasSuffix(value, ".") {
		return false
	}
	parts := strings.Split(value, ".")
	if len(parts) < 2 {
		return false
	}
	tld := parts[len(parts)-1]
	if !validFQDNTLD(tld) {
		return false
	}
	for _, part := range parts {
		if part == "" || UTF16Length(part) > 63 {
			return false
		}
		if strings.HasPrefix(part, "-") || strings.HasSuffix(part, "-") {
			return false
		}
		for _, r := range part {
			if r == '_' || (r >= 0xFF01 && r <= 0xFF5E) {
				return false
			}
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || (r >= 0x00A1 && r <= 0xFFFF) || r > 0xFFFF {
				continue
			}
			return false
		}
	}
	return true
}

func validFQDNTLD(value string) bool {
	if value == "" {
		return false
	}
	allDigits := true
	for _, r := range value {
		if r < '0' || r > '9' {
			allDigits = false
			break
		}
	}
	if allDigits {
		return false
	}
	lower := strings.ToLower(value)
	if strings.HasPrefix(lower, "xn") {
		if len(value) < 4 {
			return false
		}
		for _, r := range value[2:] {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
				continue
			}
			return false
		}
		return true
	}
	if UTF16Length(value) < 2 {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			continue
		}
		if r >= 0x00A1 && r <= 0x00A8 || r >= 0x00AA && r <= 0xD7FF || r >= 0xF900 && r <= 0xFDCF || r >= 0xFDF0 && r <= 0xFFEF {
			continue
		}
		return false
	}
	return true
}
