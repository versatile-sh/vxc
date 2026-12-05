package musttag

import "go/types"

type rule struct {
	tag    string
	argPos int
	codecs []codec
}

type codec struct {
	method  string
	params  []string
	results []string
}

func (c codec) matches(sig *types.Signature) bool {
	return sameTypes(sig.Params(), c.params) && sameTypes(sig.Results(), c.results)
}

func sameTypes(t *types.Tuple, want []string) bool {
	if t.Len() != len(want) {
		return false
	}
	for i, w := range want {
		if types.TypeString(t.At(i).Type(), nil) != w {
			return false
		}
	}
	return true
}

var (
	textMarshaler   = codec{"MarshalText", nil, []string{"[]byte", "error"}}
	textUnmarshaler = codec{"UnmarshalText", []string{"[]byte"}, []string{"error"}}
	jsonMarshaler   = codec{"MarshalJSON", nil, []string{"[]byte", "error"}}
	jsonUnmarshaler = codec{"UnmarshalJSON", []string{"[]byte"}, []string{"error"}}
	xmlMarshaler    = codec{"MarshalXML", []string{"*encoding/xml.Encoder", "encoding/xml.StartElement"}, []string{"error"}}
	xmlUnmarshaler  = codec{"UnmarshalXML", []string{"*encoding/xml.Decoder", "encoding/xml.StartElement"}, []string{"error"}}
)

type family struct {
	pkg       string
	tag       string
	marshal   []codec
	unmarshal []codec
	calls     []call
}

type call struct {
	name   string
	argPos int
	decode bool
}

var families = []family{
	{
		pkg: "encoding/json", tag: "json",
		marshal:   []codec{jsonMarshaler, textMarshaler},
		unmarshal: []codec{jsonUnmarshaler, textUnmarshaler},
		calls: []call{
			{"Marshal", 0, false}, {"MarshalIndent", 0, false}, {"Unmarshal", 1, true},
			{"(*Encoder).Encode", 0, false}, {"(*Decoder).Decode", 0, true},
		},
	},
	{
		pkg: "encoding/xml", tag: "xml",
		marshal:   []codec{xmlMarshaler, textMarshaler},
		unmarshal: []codec{xmlUnmarshaler, textUnmarshaler},
		calls: []call{
			{"Marshal", 0, false}, {"MarshalIndent", 0, false}, {"Unmarshal", 1, true},
			{"(*Encoder).Encode", 0, false}, {"(*Encoder).EncodeElement", 0, false},
			{"(*Decoder).Decode", 0, true}, {"(*Decoder).DecodeElement", 0, true},
		},
	},
	{
		pkg: "gopkg.in/yaml.v3", tag: "yaml",
		calls: []call{
			{"Marshal", 0, false}, {"Unmarshal", 1, true},
			{"(*Encoder).Encode", 0, false}, {"(*Decoder).Decode", 0, true},
		},
	},
	{
		pkg: "github.com/BurntSushi/toml", tag: "toml",
		calls: []call{
			{"Unmarshal", 1, true}, {"Decode", 1, true}, {"DecodeFile", 1, true}, {"DecodeFS", 2, true},
			{"(*Encoder).Encode", 0, false}, {"(*Decoder).Decode", 0, true},
		},
	},
	{
		pkg: "github.com/mitchellh/mapstructure", tag: "mapstructure",
		calls: []call{
			{"Decode", 1, true}, {"DecodeMetadata", 1, true}, {"WeakDecode", 1, true}, {"WeakDecodeMetadata", 1, true},
		},
	},
	{
		pkg: "github.com/jmoiron/sqlx", tag: "db",
		calls: []call{
			{"Get", 1, true}, {"GetContext", 2, true}, {"Select", 1, true}, {"SelectContext", 2, true},
			{"StructScan", 1, true}, {"(*Row).StructScan", 0, true}, {"(*Rows).StructScan", 0, true},
			{"(*Conn).GetContext", 1, true}, {"(*Conn).SelectContext", 1, true},
			{"(*DB).Get", 0, true}, {"(*DB).GetContext", 1, true}, {"(*DB).Select", 0, true}, {"(*DB).SelectContext", 1, true},
			{"(*Tx).Get", 0, true}, {"(*Tx).GetContext", 1, true}, {"(*Tx).Select", 0, true}, {"(*Tx).SelectContext", 1, true},
			{"(*Stmt).Get", 0, true}, {"(*Stmt).GetContext", 1, true}, {"(*Stmt).Select", 0, true}, {"(*Stmt).SelectContext", 1, true},
			{"(*NamedStmt).Get", 0, true}, {"(*NamedStmt).GetContext", 1, true}, {"(*NamedStmt).Select", 0, true}, {"(*NamedStmt).SelectContext", 1, true},
		},
	},
}

func builtinRules() map[string]rule {
	table := map[string]rule{}
	for _, f := range families {
		for _, c := range f.calls {
			codecs := f.marshal
			if c.decode {
				codecs = f.unmarshal
			}
			table[qualify(f.pkg, c.name)] = rule{tag: f.tag, argPos: c.argPos, codecs: codecs}
		}
	}
	return table
}

func qualify(pkg, name string) string {
	if len(name) > 2 && name[:2] == "(*" {
		return "(*" + pkg + "." + name[2:]
	}
	return pkg + "." + name
}
