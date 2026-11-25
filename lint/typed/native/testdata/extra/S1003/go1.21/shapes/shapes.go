package shapes

import (
	"bytes"
	"strings"
	str "strings"
)

const (
	notFound          = -1
	typedNotFound int = -1
)

type finder struct{}

func (finder) Index(s, sub string) int { return 0 }

func index(s string, b []byte, r rune) {
	_ = strings.Index(s, "a") != -1
	_ = strings.Index(s, "a") > -1
	_ = strings.Index(s, "a") == -1
	_ = strings.Index(s, "a") >= 0
	_ = strings.Index(s, "a") < 0
	_ = strings.Index(s, "a") == 0
	_ = strings.Index(s, "a") > 0
	_ = strings.Index(s, "a") <= -1
	_ = strings.IndexAny(s, "ab") != -1
	_ = strings.IndexRune(s, r) >= 0
	_ = strings.IndexByte(s, 'a') >= 0
	_ = strings.LastIndex(s, "a") >= 0
	_ = bytes.Index(b, b) != -1
	_ = bytes.IndexAny(b, "ab") == -1
	_ = bytes.IndexRune(b, r) < 0
	_ = (strings.Index(s, "a")) >= 0
	_ = (strings.Index)(s, "a") >= 0
	_ = strings.Index(s, "a") >= (0)
	_ = strings.Index((s), "a") >= 0
	_ = strings.Index(s, "a") != notFound
	_ = strings.Index(s, "a") != typedNotFound
	_ = strings.Index(s, "a") >= 0.0
	_ = -1 != strings.Index(s, "a")
	_ = str.Index(s, "a") >= 0
	_ = strings.Index(s, "a") != -1 && s != ""
	_ = strings.Index(
		s,
		"a",
	) >= 0
	if strings.Index(s, "a") >= 0 {
		return
	}
}

func shadowed(s string) bool {
	strings := finder{}
	return strings.Index(s, "a") >= 0
}

func spread(s []string) bool {
	return strings.Index(s[0], s[1]) >= 0
}
