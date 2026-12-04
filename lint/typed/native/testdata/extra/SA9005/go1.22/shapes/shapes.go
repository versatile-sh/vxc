package shapes

import (
	"encoding/json"
	"encoding/xml"
	"io"
)

type none struct{ a, b int }

type empty struct{}

type exported struct{ A int }

type embedsExported struct {
	exported
	b int
}

type embedsPtr struct {
	*exported
	b int
}

type embedsHidden struct {
	none
	c int
}

type withJSON struct{ a int }

func (withJSON) MarshalJSON() ([]byte, error) { return nil, nil }

type withJSONPtr struct{ a int }

func (*withJSONPtr) MarshalJSON() ([]byte, error) { return nil, nil }

type withText struct{ a int }

func (withText) MarshalText() ([]byte, error) { return nil, nil }

type withUnmarshal struct{ a int }

func (*withUnmarshal) UnmarshalJSON([]byte) error { return nil }

type withXML struct{ a int }

func (withXML) MarshalXML(*xml.Encoder, xml.StartElement) error { return nil }

type gen[T any] struct{ a T }

type genExp[T any] struct{ A T }

type alias = none

type named none

type embedsMarshaler struct {
	withJSON
	b int
}

func shapes(w io.Writer, r io.Reader, x any) {
	json.Marshal(none{})
	json.Marshal(&none{})
	json.Marshal(empty{})
	json.Marshal(exported{})
	json.Marshal(embedsExported{})
	json.Marshal(embedsPtr{})
	json.Marshal(embedsHidden{})
	json.Marshal(withJSON{})
	json.Marshal(&withJSON{})
	json.Marshal(withJSONPtr{})
	json.Marshal(&withJSONPtr{})
	json.Marshal(withText{})
	json.Marshal(embedsMarshaler{})
	json.MarshalIndent(none{}, "", "")
	json.MarshalIndent(alias{}, "", "")
	json.Marshal(named{})
	json.Marshal(gen[int]{})
	json.Marshal(genExp[int]{})
	json.Marshal(struct{ a int }{})
	json.Marshal(struct{ A int }{})
	json.Marshal(x)
	json.Marshal(1)
	json.Marshal([]none{})
	json.NewEncoder(w).Encode(none{})
	json.NewEncoder(w).Encode(&withJSON{})
	json.Unmarshal(nil, &none{})
	json.Unmarshal(nil, &withUnmarshal{})
	json.Unmarshal(nil, &withJSON{})
	json.Unmarshal(nil, none{})
	json.NewDecoder(r).Decode(&none{})
	json.NewDecoder(r).Decode(&withUnmarshal{})
	xml.Marshal(none{})
	xml.Marshal(withXML{})
	xml.Marshal(withJSON{})
	xml.Marshal(withText{})
	xml.MarshalIndent(none{}, "", "")
	xml.NewEncoder(w).Encode(none{})
	xml.Unmarshal(nil, &none{})
	xml.NewDecoder(r).Decode(&none{})
	defer json.Marshal(none{})
	go xml.Marshal(none{})
	func() {
		json.Marshal(none{})
	}()
}

func generic[T none | empty, P ~*none](t T, p P) {
	json.Marshal(t)
	json.Marshal(p)
}
