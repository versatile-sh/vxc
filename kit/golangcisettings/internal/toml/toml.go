// Package toml holds the local date and time values viper 1.12 hands golangci-lint 2.15.0 for a TOML configuration, so
// that their type names and texts match in a decoding message.
package toml

import (
	"fmt"
	"strings"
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

// From returns the TOML local value BurntSushi/toml decoded as v, a time in its date-local, datetime-local or
// time-local location, and false for any other value.
func From(v any) (any, bool) {
	t, ok := v.(time.Time)
	if !ok {
		return nil, false
	}
	date := LocalDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
	clock := LocalTime{Hour: t.Hour(), Minute: t.Minute(), Second: t.Second(), Nanosecond: t.Nanosecond()}
	switch t.Location().String() {
	case "date-local":
		return date, true
	case "time-local":
		return clock, true
	case "datetime-local":
		return LocalDateTime{date, clock}, true
	}
	return nil, false
}
