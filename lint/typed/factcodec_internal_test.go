package typed

import (
	"bytes"
	"encoding/gob"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	xctrlflow "golang.org/x/tools/go/analysis/passes/ctrlflow"

	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typed/native/ctrlflow"
	"github.com/versatile-sh/vxc/lint/typed/vet"
)

func everyFactType(t *testing.T) []reflect.Type {
	t.Helper()
	as := slices.Clone(hosted.All())
	vs, err := vet.Select(vet.Names())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range vs {
		as = append(as, a.Analyzer)
	}
	for _, r := range full.Registry {
		if r.Native != nil {
			as = append(as, r.Native)
		}
	}
	seen := map[reflect.Type]bool{}
	var out []reflect.Type
	for _, ft := range factTypesOf(as) {
		if !seen[ft] {
			seen[ft] = true
			out = append(out, ft)
		}
	}
	if len(out) < 10 {
		t.Fatalf("found %d fact types, want the facts of every registered analyzer", len(out))
	}
	return append(out, reflect.TypeFor[*marshalerFact]())
}

type pointerGob struct{ n byte }

func (p *pointerGob) GobEncode() ([]byte, error) { return []byte{p.n}, nil }

func (p *pointerGob) GobDecode(b []byte) error {
	if len(b) != 1 {
		return errFactStream
	}
	p.n = b[0]
	return nil
}

type valueGob struct{ N byte }

func (v valueGob) GobEncode() ([]byte, error) { return []byte{v.N}, nil }

func (v *valueGob) GobDecode(b []byte) error {
	if len(b) != 1 {
		return errFactStream
	}
	v.N = b[0]
	return nil
}

type marshalerFact struct {
	Pointer      *pointerGob
	Value        pointerGob
	ValuePointer *valueGob
	Plain        valueGob
	Double       **valueGob
	List         []*pointerGob
}

func fill(r *rand.Rand, v reflect.Value, depth int, field bool) {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(r.IntN(2) == 1)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(int8(r.Uint32())))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(uint64(uint8(r.Uint32())))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(float64(r.IntN(1000)) / 8)
	case reflect.String:
		v.SetString(string([]byte{'a' + byte(r.IntN(26)), 'z', 0, 0xff}[:1+r.IntN(4)]))
	case reflect.Pointer:
		if !field || depth < 4 && r.IntN(3) > 0 {
			v.Set(reflect.New(v.Type().Elem()))
			fill(r, v.Elem(), depth+1, field)
		}
	case reflect.Slice:
		if depth < 4 {
			n := r.IntN(4)
			v.Set(reflect.MakeSlice(v.Type(), n, n))
			for i := range n {
				fill(r, v.Index(i), depth+1, false)
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			fill(r, v.Index(i), depth+1, false)
		}
	case reflect.Map:
		if depth < 4 {
			m := reflect.MakeMap(v.Type())
			for range r.IntN(4) {
				k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
				fill(r, k, depth+1, false)
				fill(r, e, depth+1, false)
				m.SetMapIndex(k, e)
			}
			if m.Len() > 0 {
				v.Set(m)
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				fill(r, v.Field(i), depth+1, true)
			}
		}
	}
}

func TestEveryFactRoundTripsAsGobDecodedIt(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, ft := range everyFactType(t) {
		for range 50 {
			want := reflect.New(ft.Elem())
			fill(r, want.Elem(), 0, true)
			enc := newFactEncoder()
			if err := enc.encode(want.Interface()); err != nil {
				t.Fatalf("%s: encode: %v", ft, err)
			}
			if err := enc.encode(want.Interface()); err != nil {
				t.Fatalf("%s: encode twice: %v", ft, err)
			}
			dec, err := newFactDecoder(enc.b)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				got := reflect.New(ft.Elem())
				if err := dec.decode(got.Interface()); err != nil {
					t.Fatalf("%s: decode: %v", ft, err)
				}
				var viaGob bytes.Buffer
				gobbed := reflect.New(ft.Elem())
				if hasFields(ft) {
					if err := gob.NewEncoder(&viaGob).Encode(want.Interface()); err != nil {
						t.Fatalf("%s: gob: %v", ft, err)
					}
					if err := gob.NewDecoder(&viaGob).Decode(gobbed.Interface()); err != nil {
						t.Fatalf("%s: gob decode: %v", ft, err)
					}
				}
				if !reflect.DeepEqual(got.Interface(), gobbed.Interface()) {
					t.Fatalf("%s: decoded %+v, gob decodes %+v", ft, got.Elem(), gobbed.Elem())
				}
			}
			if len(dec.b) != 0 {
				t.Fatalf("%s: %d bytes left over", ft, len(dec.b))
			}
		}
	}
}

func TestTheNativeAndTheXToolsCtrlflowFactsStayApart(t *testing.T) {
	twins := []*analysis.Analyzer{ctrlflow.Analyzer, xctrlflow.Analyzer}
	if got := factTypesOf(twins); len(got) != 2 {
		t.Fatalf("the native and the x/tools ctrlflow facts share a key: %v", got)
	}
	s := newFactStore(nil, nil)
	for _, a := range twins {
		f := a.FactTypes[0]
		s.pkgs[pkgFact{a: a, typ: reflect.TypeOf(f)}] = f
	}
	set, err := s.encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Heads) != 2 || set.Heads[0] == set.Heads[1] {
		t.Fatalf("heads %v, want one per ctrlflow fact type", set.Heads)
	}
}

func TestAFactOfAPortDecodesForItsHostedAnalyzerAndBack(t *testing.T) {
	for _, name := range full.Names() {
		r := full.Registry[name]
		if r.Native == nil || len(r.FactTypes) == 0 {
			continue
		}
		hostedTypes, nativeTypes := factTypesOf([]*analysis.Analyzer{r.Analyzer}), factTypesOf([]*analysis.Analyzer{r.Native})
		if !slices.Equal(factBaseNames(hostedTypes), factBaseNames(nativeTypes)) {
			continue
		}
		for _, dir := range []struct{ from, to map[string]reflect.Type }{{nativeTypes, hostedTypes}, {hostedTypes, nativeTypes}} {
			for k, from := range dir.from {
				_, n, _ := strings.Cut(k, "\x00")
				to, ok := dir.to[k]
				if !ok {
					t.Errorf("%s: a fact %s written by one side has no type on the other", name, n)
					continue
				}
				enc := newFactEncoder()
				if err := enc.encode(reflect.New(from.Elem()).Interface()); err != nil {
					t.Fatalf("%s: encode %s: %v", name, n, err)
				}
				dec, err := newFactDecoder(enc.b)
				if err != nil {
					t.Fatal(err)
				}
				if err := dec.decode(reflect.New(to.Elem()).Interface()); err != nil {
					t.Errorf("%s: %s does not decode as %s: %v", name, n, to, err)
				}
			}
		}
	}
}

func factBaseNames(types map[string]reflect.Type) []string {
	var out []string
	for k := range types {
		a, n, _ := strings.Cut(k, "\x00")
		out = append(out, a+"."+n[strings.LastIndex(n, ".")+1:])
	}
	slices.Sort(out)
	return out
}

func TestAStreamOfAnotherCodecVersionIsRefused(t *testing.T) {
	if _, err := newFactDecoder([]byte{factCodecVersion + 1, 0}); err == nil {
		t.Error("a stream of another codec version decoded")
	}
}

func FuzzFactDecodeNeverPanics(f *testing.F) {
	types := []reflect.Type{}
	for _, a := range hosted.All() {
		for _, ft := range a.FactTypes {
			types = append(types, reflect.TypeOf(ft))
		}
	}
	types = append(types, reflect.TypeFor[*struct {
		M map[string][]int64
		P *struct{ S []string }
		A [3]uint16
		F float64
		B bool
	}]())
	f.Add([]byte{factCodecVersion, 1, 2, 3})
	f.Add([]byte{factCodecVersion, 0xff, 0xff, 0xff, 0xff, 0x0f})
	f.Fuzz(func(t *testing.T, raw []byte) {
		for _, ft := range types {
			dec, err := newFactDecoder(raw)
			if err != nil {
				return
			}
			for len(dec.b) > 0 {
				if dec.decode(reflect.New(ft.Elem()).Interface()) != nil {
					break
				}
			}
		}
	})
}
