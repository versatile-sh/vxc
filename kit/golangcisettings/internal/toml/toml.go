// Package toml holds the local date and time values viper 1.12 hands golangci-lint 2.15.0 for a TOML configuration, so
// that their type names and texts match in a decoding message.
package toml

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LocalDate is a TOML local date.
type LocalDate struct {
	Year  int
	Month int
	Day   int
}

// String returns the date as TOML writes it.
func (d LocalDate) String() string { return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day) }

// LocalTime is a TOML local time.
type LocalTime struct {
	Hour       int
	Minute     int
	Second     int
	Nanosecond int
	Precision  int
}

// String returns the time as TOML writes it.
func (t LocalTime) String() string {
	s := fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second)
	switch {
	case t.Precision > 0:
		s += fmt.Sprintf(".%09d", t.Nanosecond)[:t.Precision+1]
	case t.Nanosecond > 0:
		s += strings.Trim(fmt.Sprintf(".%09d", t.Nanosecond), "0")
	}
	return s
}

// LocalDateTime is a TOML local date and time.
type LocalDateTime struct {
	LocalDate
	LocalTime
}

// String returns the date and time as TOML writes them.
func (d LocalDateTime) String() string { return d.LocalDate.String() + "T" + d.LocalTime.String() }

// Clock is a time of day to the nanosecond, the key of Precisions.
type Clock struct{ Hour, Minute, Second, Nanosecond int }

var (
	fractionOnce    sync.Once
	fractionPattern *regexp.Regexp
)

func fraction() *regexp.Regexp {
	fractionOnce.Do(func() { fractionPattern = regexp.MustCompile(`(\d{2}):(\d{2}):(\d{2})\.(\d+)`) })
	return fractionPattern
}

// Precisions maps each time of day written with a fraction in the TOML text data to the number of fraction digits
// pelletier/go-toml v2 keeps for it, at most nine; the first spelling of a time wins.
func Precisions(data []byte) map[Clock]int {
	out := map[Clock]int{}
	for _, m := range fraction().FindAllSubmatch(data, -1) {
		digits := string(m[4])
		if len(digits) > 9 {
			digits = digits[:9]
		}
		ns, _ := strconv.Atoi(digits + strings.Repeat("0", 9-len(digits)))
		h, _ := strconv.Atoi(string(m[1]))
		mi, _ := strconv.Atoi(string(m[2]))
		sec, _ := strconv.Atoi(string(m[3]))
		c := Clock{h, mi, sec, ns}
		if _, ok := out[c]; !ok {
			out[c] = len(digits)
		}
	}
	return out
}

// From returns v, a time BurntSushi/toml decoded, as pelletier/go-toml v2 hands it to viper: a local date, time or
// date-time with the precision written in the text (from precisions), and an offset date-time in UTC at offset zero, else in a zone named by its offset alone.
func From(v any, precisions map[Clock]int) (any, bool) {
	t, ok := v.(time.Time)
	if !ok {
		return nil, false
	}
	date := LocalDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
	clock := LocalTime{Hour: t.Hour(), Minute: t.Minute(), Second: t.Second(), Nanosecond: t.Nanosecond()}
	clock.Precision = precisions[Clock{clock.Hour, clock.Minute, clock.Second, clock.Nanosecond}]
	switch t.Location().String() {
	case "date-local":
		return date, true
	case "time-local":
		return clock, true
	case "datetime-local":
		return LocalDateTime{date, clock}, true
	}
	if _, offset := t.Zone(); offset != 0 {
		return t.In(time.FixedZone("", offset)), true
	}
	return t.UTC(), true
}
