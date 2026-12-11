// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test2json

import (
	"math"
	"strconv"
	"time"
	"unicode/utf8"
)

const hexDigits = "0123456789abcdef"

var safeASCII = func() (t [utf8.RuneSelf]bool) {
	for i := ' '; i < utf8.RuneSelf; i++ {
		t[i] = true
	}
	for _, c := range `"\<>&` {
		t[c] = false
	}
	return t
}()

func appendEvent(dst []byte, e *event) ([]byte, bool) {
	if e.Elapsed != nil && (math.IsNaN(*e.Elapsed) || math.IsInf(*e.Elapsed, 0)) {
		return dst, false
	}
	n0 := len(dst)
	dst = append(dst, '{')
	if e.Time != nil {
		dst = append(dst, `"Time":"`...)
		at := len(dst)
		dst = e.Time.AppendFormat(dst, time.RFC3339Nano)
		if !strictRFC3339(dst[at:]) {
			return dst[:n0], false
		}
		dst = append(dst, `",`...)
	}
	dst = append(dst, `"Action":`...)
	dst = appendString(dst, e.Action)
	dst = appendField(dst, `,"Package":`, e.Package)
	dst = appendField(dst, `,"Test":`, e.Test)
	if e.Elapsed != nil {
		dst = append(dst, `,"Elapsed":`...)
		dst = appendFloat(dst, *e.Elapsed)
	}
	if e.Output != nil {
		dst = append(dst, `,"Output":`...)
		dst = appendString(dst, *e.Output)
	}
	dst = appendField(dst, `,"OutputType":`, e.OutputType)
	dst = appendField(dst, `,"Key":`, e.Key)
	dst = appendField(dst, `,"Value":`, e.Value)
	dst = appendField(dst, `,"Path":`, e.Path)
	return append(dst, '}'), true
}

func strictRFC3339(b []byte) bool {
	if len(b) < len("0000-00-00T00:00:00Z") || b[len("9999")] != '-' {
		return false
	}
	if b[len(b)-1] == 'Z' {
		return true
	}
	c := b[len(b)-len("Z07:00")]
	return !('0' <= c && c <= '9') && 10*(b[len(b)-5]-'0')+(b[len(b)-4]-'0') < 24
}

func appendField[S ~string | ~[]byte](dst []byte, name string, s S) []byte {
	if len(s) == 0 {
		return dst
	}
	return appendString(append(dst, name...), s)
}

func appendString[S ~string | ~[]byte](dst []byte, s S) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); {
		if b := s[i]; b < utf8.RuneSelf {
			if safeASCII[b] {
				i++
				continue
			}
			dst = append(dst, s[start:i]...)
			switch b {
			case '\\', '"':
				dst = append(dst, '\\', b)
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[b>>4], hexDigits[b&0xF])
			}
			i++
			start = i
			continue
		}
		n := min(len(s)-i, utf8.UTFMax)
		c, size := utf8.DecodeRuneInString(string(s[i : i+n]))
		if c == utf8.RuneError && size == 1 {
			dst = append(dst, s[start:i]...)
			dst = append(dst, `�`...)
			i += size
			start = i
			continue
		}
		if c == ' ' || c == ' ' {
			dst = append(dst, s[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', hexDigits[c&0xF])
			i += size
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, s[start:]...)
	return append(dst, '"')
}

func appendFloat(dst []byte, f float64) []byte {
	abs := math.Abs(f)
	format := byte('f')
	if abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		format = 'e'
	}
	dst = strconv.AppendFloat(dst, f, format, -1, 64)
	if format == 'e' {
		if n := len(dst); n >= 4 && dst[n-4] == 'e' && dst[n-3] == '-' && dst[n-2] == '0' {
			dst[n-2] = dst[n-1]
			dst = dst[:n-1]
		}
	}
	return dst
}
