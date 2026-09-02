package sender

import (
	"encoding/base64"
	"unicode"
	"unicode/utf8"
)

func base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// encodeDisplayName renders a From/Reply-To display name for a MIME header.
// Pure-ASCII names pass through untouched (widest provider compatibility);
// anything else is RFC 2047 B-word encoded, because a raw UTF-8 name makes
// the header illegal and strict providers (SES included) reject the message.
func encodeDisplayName(name string) string {
	if name == "" || isASCII(name) {
		return name
	}
	if !utf8.ValidString(name) {
		return ""
	}
	return "=?UTF-8?B?" + base64Encode(name) + "?="
}
