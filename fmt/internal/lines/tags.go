package lines

import (
	"errors"
	"go/ast"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

var multiTag = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile("`( *[a-zA-Z0-9_-]+:\".*\" *){2,}`") })

func hasMultipleTagEntries(lines []string) bool {
	return slices.ContainsFunc(lines, multiTag().MatchString)
}

type tagEntry struct{ key, content string }

var errBadTag = errors.New("malformed struct tag")

func parseTag(tag string) ([]*tagEntry, error) {
	var out []*tagEntry
	byKey := map[string]*tagEntry{}
	for tag != "" {
		tag = strings.TrimLeft(tag, " ")
		if tag == "" {
			break
		}
		i := 0
		for i < len(tag) && tag[i] > ' ' && tag[i] != ':' && tag[i] != '"' && tag[i] != 0x7f {
			i++
		}
		if i == 0 || i+1 >= len(tag) || tag[i] != ':' || tag[i+1] != '"' {
			return nil, errBadTag
		}
		key := tag[:i]
		tag = tag[i+1:]
		i = 1
		for i < len(tag) && tag[i] != '"' {
			if tag[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(tag) {
			return nil, errBadTag
		}
		value, err := strconv.Unquote(tag[:i+1])
		if err != nil {
			return nil, err
		}
		tag = tag[i+1:]
		content := key + ":" + strconv.Quote(value)
		if e, ok := byKey[key]; ok {
			e.content += " " + content
			continue
		}
		e := &tagEntry{key: key, content: content}
		byKey[key] = e
		out = append(out, e)
	}
	return out, nil
}

func (s *shortener) tags(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	var block []*ast.Field
	for i, f := range fl.List {
		if i > 0 && s.endsBlock(fl.List[i-1], f) {
			s.align(block)
			block = block[:0]
		}
		block = append(block, f)
	}
	s.align(block)
}

func (s *shortener) endsBlock(prev, f *ast.Field) bool {
	start := f.Pos()
	if f.Doc != nil {
		for _, c := range f.Doc.List {
			if !strings.HasPrefix(c.Text, marker) {
				return true
			}
		}
		start = f.Doc.Pos()
	}
	end := prev.End()
	if prev.Comment != nil {
		end = prev.Comment.End()
	}
	return s.tf.Line(start) > s.tf.Line(end)+1
}

func typeWidth(e ast.Expr) (int, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		return len(x.Name), true
	case *ast.ArrayType:
		w, ok := typeWidth(x.Elt)
		return 2 + w, ok
	case *ast.StarExpr:
		w, ok := typeWidth(x.X)
		return 1 + w, ok
	case *ast.MapType:
		k, ok1 := typeWidth(x.Key)
		v, ok2 := typeWidth(x.Value)
		return 5 + k + v, ok1 && ok2
	case *ast.ChanType:
		w, ok := typeWidth(x.Value)
		if x.Dir == ast.SEND|ast.RECV {
			return 5 + w, ok
		}
		return 7 + w, ok
	}
	return 0, false
}

func (s *shortener) align(fields []*ast.Field) {
	widths := map[string]int{}
	var keys []string
	kvs := make([]map[string]string, len(fields))
	maxType, invalid := 0, false
	for i, f := range fields {
		if len(f.Names) > 0 {
			if w, ok := typeWidth(f.Type); !ok {
				invalid = true
			} else {
				maxType = max(maxType, w)
			}
		}
		if f.Tag == nil || len(f.Tag.Value) < 2 || f.Tag.Value[0] != '`' {
			continue
		}
		entries, err := parseTag(f.Tag.Value[1 : len(f.Tag.Value)-1])
		if err != nil {
			return
		}
		for _, e := range entries {
			w := utf8.RuneCountInString(e.content)
			if old, ok := widths[e.key]; !ok {
				keys = append(keys, e.key)
				widths[e.key] = w
			} else {
				widths[e.key] = max(old, w)
			}
			if kvs[i] == nil {
				kvs[i] = map[string]string{}
			}
			kvs[i][e.key] = e.content
		}
	}
	for i, f := range fields {
		if kvs[i] == nil {
			continue
		}
		var parts []string
		if len(f.Names) == 0 && maxType > 0 && !invalid {
			parts = append(parts, strings.Repeat(" ", maxType))
		}
		for _, k := range keys {
			content := kvs[i][k]
			if len(f.Names) > 0 || !invalid {
				content += strings.Repeat(" ", widths[k]-utf8.RuneCountInString(content))
			}
			parts = append(parts, content)
		}
		s.replace(f.Tag, "`"+strings.TrimRight(strings.Join(parts, " "), " ")+"`")
	}
}
