package sa5008

import (
	"fmt"
	"go/types"
	"reflect"
	"strconv"
	"strings"
)

type typeAndCanAddr struct {
	Type    types.Type
	canAddr bool
}

type structField struct {
	Index []int
	Name  string
	Tag   reflect.StructTag
	Type  typeAndCanAddr
}

func (t typeAndCanAddr) Field(i int) structField {
	st := t.Type.Underlying().(*types.Struct)
	f := st.Field(i)
	return structField{
		Index: []int{i},
		Name:  f.Name(),
		Tag:   reflect.StructTag(st.Tag(i)),
		Type:  typeAndCanAddr{Type: f.Type(), canAddr: t.canAddr},
	}
}

func (t typeAndCanAddr) IsPtr() bool {
	_, ok := t.Type.Underlying().(*types.Pointer)
	return ok
}

func (t typeAndCanAddr) IsStruct() bool {
	_, ok := t.Type.Underlying().(*types.Struct)
	return ok
}

func (t typeAndCanAddr) NumField() int { return t.Type.Underlying().(*types.Struct).NumFields() }

func (t typeAndCanAddr) String() string { return t.Type.String() }

func (t typeAndCanAddr) Elem() typeAndCanAddr {
	switch typ := t.Type.Underlying().(type) {
	case *types.Pointer:
		return typeAndCanAddr{Type: typ.Elem(), canAddr: true}
	case *types.Slice:
		return typeAndCanAddr{Type: typ.Elem(), canAddr: true}
	case *types.Array:
		return typeAndCanAddr{Type: typ.Elem(), canAddr: t.canAddr}
	case *types.Map:
		return typeAndCanAddr{Type: typ.Elem(), canAddr: false}
	default:
		panic(fmt.Sprintf("unhandled type %T", typ))
	}
}

type fieldInfo struct {
	idx     []int
	name    string
	xmlns   string
	flags   fieldFlags
	parents []string
}

type fieldFlags int

const (
	fElement fieldFlags = 1 << iota
	fAttr
	fCDATA
	fCharData
	fInnerXML
	fComment
	fAny

	fOmitEmpty

	fMode = fElement | fAttr | fCDATA | fCharData | fInnerXML | fComment | fAny

	xmlName = "XMLName"
)

func (f fieldFlags) String() string {
	switch f {
	case fAttr:
		return "attr"
	case fCDATA:
		return "cdata"
	case fCharData:
		return "chardata"
	case fInnerXML:
		return "innerxml"
	case fComment:
		return "comment"
	case fAny:
		return "any"
	case fOmitEmpty:
		return "omitempty"
	case fAny | fAttr:
		return "any,attr"
	default:
		return strconv.Itoa(int(f))
	}
}

func structFieldInfo(f structField) (*fieldInfo, error) {
	finfo := &fieldInfo{idx: f.Index}
	tag := f.Tag.Get("xml")
	if i := strings.Index(tag, " "); i >= 0 {
		finfo.xmlns, tag = tag[:i], tag[i+1:]
	}
	tokens := strings.Split(tag, ",")
	if len(tokens) == 1 {
		finfo.flags = fElement
	} else {
		tag = tokens[0]
		for _, flag := range tokens[1:] {
			switch flag {
			case "attr":
				finfo.flags |= fAttr
			case "cdata":
				finfo.flags |= fCDATA
			case "chardata":
				finfo.flags |= fCharData
			case "innerxml":
				finfo.flags |= fInnerXML
			case "comment":
				finfo.flags |= fComment
			case "any":
				finfo.flags |= fAny
			case "omitempty":
				finfo.flags |= fOmitEmpty
			}
		}
		switch mode := finfo.flags & fMode; mode {
		case 0:
			finfo.flags |= fElement
		case fAttr, fCDATA, fCharData, fInnerXML, fComment, fAny, fAny | fAttr:
			if f.Name == xmlName {
				return nil, fmt.Errorf("cannot use option %s on XMLName field", mode)
			} else if tag != "" && mode != fAttr {
				return nil, fmt.Errorf("cannot specify name together with option ,%s", mode)
			}
		default:
			return nil, fmt.Errorf("invalid combination of options: %q", f.Tag.Get("xml"))
		}
		if finfo.flags&fMode == fAny {
			finfo.flags |= fElement
		}
		if finfo.flags&fOmitEmpty != 0 && finfo.flags&(fElement|fAttr) == 0 {
			return nil, fmt.Errorf("can only use omitempty on elements and attributes")
		}
	}
	if finfo.xmlns != "" && tag == "" {
		return nil, fmt.Errorf("namespace without name: %q", f.Tag.Get("xml"))
	}
	if f.Name == xmlName {
		finfo.name = tag
		return finfo, nil
	}
	if tag == "" {
		if xmlname := lookupXMLName(f.Type); xmlname != nil {
			finfo.xmlns, finfo.name = xmlname.xmlns, xmlname.name
		} else {
			finfo.name = f.Name
		}
		return finfo, nil
	}
	parents := strings.Split(tag, ">")
	if parents[0] == "" {
		parents[0] = f.Name
	}
	if parents[len(parents)-1] == "" {
		return nil, fmt.Errorf("trailing '>'")
	}
	finfo.name = parents[len(parents)-1]
	if len(parents) > 1 {
		if (finfo.flags & fElement) == 0 {
			return nil, fmt.Errorf("%s chain not valid with %s flag", tag, strings.Join(tokens[1:], ","))
		}
		finfo.parents = parents[:len(parents)-1]
	}
	if finfo.flags&fElement != 0 {
		ftyp := f.Type
		xmlname := lookupXMLName(ftyp)
		if xmlname != nil && xmlname.name != finfo.name {
			return nil, fmt.Errorf("name %q conflicts with name %q in %s.XMLName", finfo.name, xmlname.name, ftyp)
		}
	}
	return finfo, nil
}

func lookupXMLName(typ typeAndCanAddr) *fieldInfo {
	seen := map[typeAndCanAddr]struct{}{}
	for typ.IsPtr() {
		typ = typ.Elem()
		if _, ok := seen[typ]; ok {
			return nil
		}
		seen[typ] = struct{}{}
	}
	if !typ.IsStruct() {
		return nil
	}
	for i, n := 0, typ.NumField(); i < n; i++ {
		f := typ.Field(i)
		if f.Name != xmlName {
			continue
		}
		finfo, err := structFieldInfo(f)
		if err == nil && finfo.name != "" {
			return finfo
		}
		break
	}
	return nil
}
