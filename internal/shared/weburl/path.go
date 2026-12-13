package weburl

import "strings"

// parseSameOriginPath reproduces the pathname and search that
// new URL(value, "http://callback.invalid") yields for a value that starts
// with a single "/" and has no backslash or control character (the caller
// guarantees both), following the WHATWG URL path and query states.
func parseSameOriginPath(value string) (pathname, search string) {
	value = strings.TrimRight(value, " ")
	value, _, _ = strings.Cut(value, "#")
	rest, query, hasQuery := strings.Cut(value, "?")

	segments := strings.Split(rest[1:], "/")
	path := make([]string, 0, len(segments))
	for i, segment := range segments {
		last := i == len(segments)-1
		switch {
		case isDoubleDot(segment):
			if len(path) > 0 {
				path = path[:len(path)-1]
			}
			if last {
				path = append(path, "")
			}
		case isSingleDot(segment):
			if last {
				path = append(path, "")
			}
		default:
			path = append(path, percentEncode(segment, inPathEncodeSet))
		}
	}
	pathname = "/" + strings.Join(path, "/")
	if hasQuery && query != "" {
		search = "?" + percentEncode(query, inQueryEncodeSet)
	}
	return pathname, search
}

func isSingleDot(s string) bool {
	return s == "." || strings.EqualFold(s, "%2e")
}

func isDoubleDot(s string) bool {
	switch strings.ToLower(s) {
	case "..", ".%2e", "%2e.", "%2e%2e":
		return true
	}
	return false
}

func inQueryEncodeSet(c rune) bool {
	return c <= 0x20 || c > 0x7e || c == '"' || c == '#' || c == '<' || c == '>' || c == '\''
}

func inPathEncodeSet(c rune) bool {
	return c <= 0x20 || c > 0x7e || strings.ContainsRune("\"#<>?`{}^", c)
}

func percentEncode(s string, inSet func(rune) bool) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for _, r := range s {
		if !inSet(r) {
			b.WriteRune(r)
			continue
		}
		for _, c := range []byte(string(r)) {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}
