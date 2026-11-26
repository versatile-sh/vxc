package shapes

import "encoding/xml"

type Named struct {
	XMLName xml.Name `xml:"named"`
}

type Loop *Loop

type Number interface{ ~int | ~float64 }

type Generic[T any, N Number] struct {
	A T  `json:"a,string"`
	B N  `json:"b,string"`
	C *N `json:"c,string"`
}

type T struct {
	Quoted   int "json:\"quoted,omitempty\""
	Escaped  int "json:\"a\\\"b\""
	Twice    int `json:"a" json:"b"`
	Broken   int `json:"a`
	NoColon  int `json`
	Space    int ` json:"x"`
	Dash     int `json:"-,"`
	OnlyDash int `json:"-"`
	unexp    int `json:"u"`
	Embedded `json:"e,inline"`
	Single   int    `json:"'single'"`
	BadQuote int    `json:"'unterminated"`
	Opts     int    `json:",omitEmpty,omitempty,omitempty"`
	Case     int    `json:",case"`
	CaseBad  int    `json:",case:loud"`
	CaseQ    int    `json:",case:'ignore'"`
	Format   int    `json:",format:RFC3339,omitempty"`
	Fmt      int    `json:",format"`
	Trailing int    `json:"x,"`
	Unknown  int    `json:",bogus"`
	Str      string `json:",string"`
	StrPtr   *int   `json:",string"`
	StrIface any    `json:",string"`
	StrSlice []int  `json:",string"`
	Inline   int    `json:",inline,unknown"`
	Utf8     int    "json:\"\xff\""
	Weird    int    `json:"a\b"`
	Lead     int    `json:"9x"`
}

type Embedded struct{}

type X struct {
	A, B    int    `xml:"a"`
	C       string `xml:"c,attr,chardata"`
	D       string `xml:"d,attr,attr"`
	E       string `xml:",bogus"`
	F       string `xml:"ns f"`
	G       string `xml:"ns "`
	H       string `xml:"a>b>"`
	I       string `xml:"a>b,attr"`
	J       Named  `xml:"other"`
	K       *Named `xml:"named"`
	L       Loop   `xml:"loop"`
	M       string `xml:",omitempty,chardata"`
	XMLName string `xml:"x,attr"`
	N       string `xml:",any,attr"`
	O       string `xml:"-"`
	P       string `xml:",innerxml,comment"`
	Q       string `xml:"q" xml:"r"`
	R       string `xml:",cdata"`
	S       string `xml:"s,cdata"`
}

var _ = struct {
	V int `json:"v,string,string"`
}{}

func local() {
	type inner struct {
		W int `json:"w,omitzero" xml:"w,omitempty"`
	}
	_ = inner{}
}
