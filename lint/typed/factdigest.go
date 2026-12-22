package typed

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
)

func digestFacts(facts []exported) (cache.Key, bool) {
	var b []byte
	for _, e := range facts {
		for _, s := range []string{e.head.Analyzer, e.head.Obj, e.head.Type} {
			b = appendString(b, s)
		}
		var ok bool
		if b, ok = appendFact(b, e.fact); !ok {
			return cache.Key{}, false
		}
	}
	return sha256.Sum256(b), true
}

func appendFact(b []byte, f analysis.Fact) ([]byte, bool) {
	return appendValue(b, reflect.ValueOf(f), 0)
}

const maxFactDepth = 64

func appendString(b []byte, s string) []byte {
	return append(binary.AppendUvarint(b, uint64(len(s))), s...)
}

func appendValue(b []byte, v reflect.Value, depth int) ([]byte, bool) {
	if depth > maxFactDepth {
		return b, false
	}
	var ok bool
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			return append(b, 1), true
		}
		return append(b, 0), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return binary.AppendVarint(b, v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return binary.AppendUvarint(b, v.Uint()), true
	case reflect.Float32, reflect.Float64:
		return binary.AppendUvarint(b, math.Float64bits(v.Float())), true
	case reflect.String:
		return appendString(b, v.String()), true
	case reflect.Pointer:
		if v.IsNil() {
			return append(b, 0), true
		}
		return appendValue(append(b, 1), v.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		b = binary.AppendVarint(b, int64(v.Len()))
		for i := range v.Len() {
			if b, ok = appendValue(b, v.Index(i), depth+1); !ok {
				return b, false
			}
		}
		return b, true
	case reflect.Struct:
		for i := range v.NumField() {
			if b, ok = appendValue(b, v.Field(i), depth+1); !ok {
				return b, false
			}
		}
		return b, true
	case reflect.Map:
		if v.IsNil() {
			return append(b, 0), true
		}
		type pair struct{ key, value []byte }
		pairs := make([]pair, 0, v.Len())
		for it := v.MapRange(); it.Next(); {
			key, ok := appendValue(nil, it.Key(), depth+1)
			if !ok {
				return b, false
			}
			value, ok := appendValue(nil, it.Value(), depth+1)
			if !ok {
				return b, false
			}
			pairs = append(pairs, pair{key, value})
		}
		slices.SortFunc(pairs, func(x, y pair) int { return cmp.Or(bytes.Compare(x.key, y.key), bytes.Compare(x.value, y.value)) })
		b = binary.AppendUvarint(append(b, 1), uint64(len(pairs)))
		for _, p := range pairs {
			b = append(append(b, p.key...), p.value...)
		}
		return b, true
	}
	return b, false
}
