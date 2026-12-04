package loggercheck

import (
	"errors"
	"fmt"
	"go/types"
	"strings"
)

var errInvalidRule = errors.New("invalid rule format")

type ruleset struct {
	name          string
	packageImport string
	rules         []funcRule
	indexByName   map[string][]int
}

type funcRule struct {
	receiverType string
	funcName     string
	isReceiver   bool
}

func (rs ruleset) filter() string {
	switch rs.name {
	case "zap":
		return "Field"
	case "slog":
		return "Attr"
	}
	return ""
}

func (rs ruleset) match(fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	for _, idx := range rs.indexByName[fn.Name()] {
		if matchRule(&rs.rules[idx], sig) {
			return true
		}
	}
	return false
}

func matchRule(p *funcRule, sig *types.Signature) bool {
	recv := sig.Recv()
	isReceiver := recv != nil
	if isReceiver != p.isReceiver {
		return false
	}
	if isReceiver && receiverTypeOf(recv.Type()) != p.receiverType {
		return false
	}
	return true
}

func receiverTypeOf(recvType types.Type) string {
	var recvNamed *types.Named
	buf := &strings.Builder{}
	switch recvType := recvType.(type) {
	case *types.Pointer:
		buf.WriteByte('*')
		if elem, ok := recvType.Elem().(*types.Named); ok {
			recvNamed = elem
		}
	case *types.Named:
		recvNamed = recvType
	}
	if recvNamed == nil {
		return ""
	}
	buf.WriteString(recvNamed.Obj().Name())
	if typeParams := recvNamed.TypeParams(); typeParams.Len() > 0 {
		buf.WriteByte('[')
		for i := 0; i < typeParams.Len(); i++ {
			if i > 0 {
				buf.WriteByte(',')
			}
			buf.WriteString(typeParams.At(i).Obj().Name())
		}
		buf.WriteByte(']')
	}
	return buf.String()
}

func parseFuncRule(rule string) (string, funcRule, error) {
	var pat funcRule
	lastDot := strings.LastIndexFunc(rule, func(r rune) bool {
		return r == '.' || r == '/'
	})
	if lastDot == -1 || rule[lastDot] == '/' {
		return "", pat, errInvalidRule
	}

	importOrReceiver := rule[:lastDot]
	pat.funcName = rule[lastDot+1:]

	if !strings.HasPrefix(rule, "(") {
		return importOrReceiver, pat, nil
	}
	if !strings.HasSuffix(importOrReceiver, ")") {
		return "", funcRule{}, errInvalidRule
	}

	var isPointerReceiver bool
	pat.isReceiver = true
	receiver := importOrReceiver[1 : len(importOrReceiver)-1]
	if strings.HasPrefix(receiver, "*") {
		isPointerReceiver = true
		receiver = receiver[1:]
	}

	typeDotIdx := strings.LastIndexFunc(receiver, func(r rune) bool {
		return r == '.' || r == '/'
	})
	if typeDotIdx == -1 || receiver[typeDotIdx] == '/' {
		return "", funcRule{}, errInvalidRule
	}
	receiverType := receiver[typeDotIdx+1:]
	if isPointerReceiver {
		receiverType = "*" + receiverType
	}
	pat.receiverType = receiverType
	return receiver[:typeDotIdx], pat, nil
}

func parseRules(lines []string) ([]ruleset, error) {
	rulesByImport := make(map[string][]funcRule)
	var order []string
	for i, line := range lines {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		packageImport, pat, err := parseFuncRule(line)
		if err != nil {
			return nil, fmt.Errorf("error parse rule at line %d: %w", i+1, err)
		}
		if _, seen := rulesByImport[packageImport]; !seen {
			order = append(order, packageImport)
		}
		rulesByImport[packageImport] = append(rulesByImport[packageImport], pat)
	}

	var result []ruleset
	for _, packageImport := range order {
		rules := rulesByImport[packageImport]
		indexByName := make(map[string][]int, len(rules))
		for idx, rule := range rules {
			indexByName[rule.funcName] = append(indexByName[rule.funcName], idx)
		}
		result = append(result, ruleset{
			name:          "custom",
			packageImport: packageImport,
			rules:         rules,
			indexByName:   indexByName,
		})
	}
	return result, nil
}

func mustStaticRuleset(name string, lines []string) ruleset {
	if len(lines) == 0 {
		panic(errors.New("no rules provided"))
	}
	rulesets, err := parseRules(lines)
	if err != nil {
		panic(err)
	}
	if len(rulesets) != 1 {
		panic(fmt.Errorf("expected 1 ruleset, got %d", len(rulesets)))
	}
	rs := rulesets[0]
	rs.name = name
	return rs
}
