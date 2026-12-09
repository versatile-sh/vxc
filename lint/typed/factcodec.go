package typed

import (
	"encoding"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"
)

const factCodecVersion = 1

var (
	errFactStream = errors.New("malformed fact stream")
	marshalers    = sync.OnceValue(func() []reflect.Type {
		return []reflect.Type{reflect.TypeFor[gobEncoder](), reflect.TypeFor[encoding.BinaryMarshaler](), reflect.TypeFor[encoding.TextMarshaler]()}
	})
)

type gobEncoder interface{ GobEncode() ([]byte, error) }

type gobDecoder interface{ GobDecode([]byte) error }

type factEncoder struct{ b []byte }

func newFactEncoder() *factEncoder { return &factEncoder{b: []byte{factCodecVersion}} }

func (e *factEncoder) encode(fact any) error {
	v := reflect.ValueOf(fact)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("fact %T is not a non-nil pointer", fact)
	}
	return e.value(v.Elem())
}

func marshaler(t reflect.Type) (kind int, byPointer bool) {
	if t.Kind() == reflect.Pointer {
		return 0, false
	}
	for i, m := range marshalers() {
		if t.Implements(m) {
			return i + 1, false
		}
		if reflect.PointerTo(t).Implements(m) {
			return i + 1, true
		}
	}
	return 0, false
}

func marshal(v reflect.Value, kind int) ([]byte, error) {
	m := addressable(v).Interface()
	switch kind {
	case 1:
		return m.(gobEncoder).GobEncode()
	case 2:
		return m.(encoding.BinaryMarshaler).MarshalBinary()
	}
	return m.(encoding.TextMarshaler).MarshalText()
}

func unmarshal(p reflect.Value, kind int, raw []byte) error {
	u := p.Interface()
	if d, ok := u.(gobDecoder); ok && kind == 1 {
		return d.GobDecode(raw)
	}
	if d, ok := u.(encoding.BinaryUnmarshaler); ok && kind == 2 {
		return d.UnmarshalBinary(raw)
	}
	if d, ok := u.(encoding.TextUnmarshaler); ok && kind == 3 {
		return d.UnmarshalText(raw)
	}
	return fmt.Errorf("fact type %s marshals but does not unmarshal", p.Type().Elem())
}

func addressable(v reflect.Value) reflect.Value {
	if v.CanAddr() {
		return v.Addr()
	}
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	return p
}

func sentInStruct(v reflect.Value) bool {
	indirect := false
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return false
		}
		v, indirect = v.Elem(), true
	}
	if kind, byPointer := marshaler(v.Type()); kind > 0 {
		return indirect || byPointer || !v.IsZero()
	}
	switch v.Kind() {
	case reflect.Struct, reflect.Array:
		return true
	case reflect.Map:
		return !v.IsNil()
	case reflect.Slice, reflect.String:
		return v.Len() > 0
	}
	return !v.IsZero()
}

func (e *factEncoder) raw(b []byte) {
	e.b = binary.AppendUvarint(e.b, uint64(len(b)))
	e.b = append(e.b, b...)
}

func (e *factEncoder) value(v reflect.Value) error {
	if kind, _ := marshaler(v.Type()); kind > 0 {
		out, err := marshal(v, kind)
		if err != nil {
			return err
		}
		e.raw(out)
		return nil
	}
	switch v.Kind() {
	case reflect.Bool:
		e.b = append(e.b, boolByte(v.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		e.b = binary.AppendVarint(e.b, v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		e.b = binary.AppendUvarint(e.b, v.Uint())
	case reflect.Float32, reflect.Float64:
		e.b = binary.LittleEndian.AppendUint64(e.b, math.Float64bits(v.Float()))
	case reflect.Complex64, reflect.Complex128:
		c := v.Complex()
		e.b = binary.LittleEndian.AppendUint64(e.b, math.Float64bits(real(c)))
		e.b = binary.LittleEndian.AppendUint64(e.b, math.Float64bits(imag(c)))
	case reflect.String:
		e.raw([]byte(v.String()))
	case reflect.Pointer:
		e.b = append(e.b, boolByte(!v.IsNil()))
		if !v.IsNil() {
			return e.value(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		e.b = binary.AppendUvarint(e.b, uint64(v.Len()))
		for i := range v.Len() {
			if err := e.value(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		e.b = binary.AppendUvarint(e.b, uint64(v.Len()))
		for it := v.MapRange(); it.Next(); {
			if err := e.value(it.Key()); err != nil {
				return err
			}
			if err := e.value(it.Value()); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			f := v.Field(i)
			sent := sentInStruct(f)
			e.b = append(e.b, boolByte(sent))
			if sent {
				if err := e.value(f); err != nil {
					return err
				}
			}
		}
	default:
		return fmt.Errorf("fact type %s holds a %s, which the fact codec does not encode", v.Type(), v.Kind())
	}
	return nil
}

func boolByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}

type factDecoder struct{ b []byte }

func newFactDecoder(stream []byte) (*factDecoder, error) {
	if len(stream) == 0 {
		return &factDecoder{}, nil
	}
	if stream[0] != factCodecVersion {
		return nil, fmt.Errorf("fact stream version %d, want %d", stream[0], factCodecVersion)
	}
	return &factDecoder{b: stream[1:]}, nil
}

func (d *factDecoder) decode(fact any) error {
	v := reflect.ValueOf(fact)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errFactStream
	}
	return d.value(v.Elem())
}

func (d *factDecoder) uvarint() (uint64, error) {
	x, n := binary.Uvarint(d.b)
	if n <= 0 {
		return 0, errFactStream
	}
	d.b = d.b[n:]
	return x, nil
}

func (d *factDecoder) length() (int, error) {
	n, err := d.uvarint()
	if err != nil || n > uint64(len(d.b)) {
		return 0, errFactStream
	}
	return int(n), nil
}

func (d *factDecoder) raw() ([]byte, error) {
	n, err := d.length()
	if err != nil {
		return nil, err
	}
	out := d.b[:n:n]
	d.b = d.b[n:]
	return out, nil
}

func (d *factDecoder) fixed() (uint64, error) {
	if len(d.b) < 8 {
		return 0, errFactStream
	}
	x := binary.LittleEndian.Uint64(d.b)
	d.b = d.b[8:]
	return x, nil
}

func (d *factDecoder) flag() (bool, error) {
	if len(d.b) == 0 || d.b[0] > 1 {
		return false, errFactStream
	}
	f := d.b[0] == 1
	d.b = d.b[1:]
	return f, nil
}

func (d *factDecoder) value(v reflect.Value) error {
	if kind, _ := marshaler(v.Type()); kind > 0 {
		raw, err := d.raw()
		if err != nil {
			return err
		}
		p := reflect.New(v.Type())
		err = unmarshal(p, kind, raw)
		v.Set(p.Elem())
		return err
	}
	switch v.Kind() {
	case reflect.Bool:
		f, err := d.flag()
		v.SetBool(f)
		return err
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		x, n := binary.Varint(d.b)
		if n <= 0 || v.OverflowInt(x) {
			return errFactStream
		}
		d.b = d.b[n:]
		v.SetInt(x)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		x, err := d.uvarint()
		if err != nil || v.OverflowUint(x) {
			return errFactStream
		}
		v.SetUint(x)
	case reflect.Float32, reflect.Float64:
		x, err := d.fixed()
		v.SetFloat(math.Float64frombits(x))
		return err
	case reflect.Complex64, reflect.Complex128:
		re, err := d.fixed()
		if err != nil {
			return err
		}
		im, err := d.fixed()
		v.SetComplex(complex(math.Float64frombits(re), math.Float64frombits(im)))
		return err
	case reflect.String:
		raw, err := d.raw()
		v.SetString(string(raw))
		return err
	case reflect.Pointer:
		set, err := d.flag()
		if err != nil || !set {
			return err
		}
		p := reflect.New(v.Type().Elem())
		v.Set(p)
		return d.value(p.Elem())
	case reflect.Slice:
		n, err := d.length()
		if err != nil || n == 0 {
			return err
		}
		v.Set(reflect.MakeSlice(v.Type(), n, n))
		for i := range n {
			if err := d.value(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Array:
		n, err := d.uvarint()
		if err != nil || n != uint64(v.Len()) {
			return errFactStream
		}
		for i := range v.Len() {
			if err := d.value(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		n, err := d.length()
		if err != nil {
			return err
		}
		m := reflect.MakeMapWithSize(v.Type(), n)
		for range n {
			k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			if err := d.value(k); err != nil {
				return err
			}
			if err := d.value(e); err != nil {
				return err
			}
			m.SetMapIndex(k, e)
		}
		v.Set(m)
	case reflect.Struct:
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			sent, err := d.flag()
			if err != nil {
				return err
			}
			if sent {
				if err := d.value(v.Field(i)); err != nil {
					return err
				}
			}
		}
	default:
		return fmt.Errorf("fact type %s holds a %s, which the fact codec does not decode", v.Type(), v.Kind())
	}
	return nil
}
