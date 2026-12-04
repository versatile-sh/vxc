// Package sa1020 is staticcheck's SA1020 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1020

import (
	"go/constant"
	"net"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1020 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1020", "Using an invalid host:port pair with a 'net.Listen'-related function", checkListenAddressRules)

var checkListenAddressRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"net/http.ListenAndServe":    checkValidHostPort(0),
		"net/http.ListenAndServeTLS": checkValidHostPort(0),
	}
})

func checkValidHostPort(arg int) callcheck.Check {
	return func(call *callcheck.Call) {
		if !validHostPort(call.Args[arg].Value) {
			const MsgInvalidHostPort = "invalid port or service name in host:port pair"
			call.Args[arg].Invalid(MsgInvalidHostPort)
		}
	}
}

func validHostPort(v callcheck.Value) bool {
	if k := callcheck.ExtractConstExpectKind(v, constant.String); k != nil {
		s := constant.StringVal(k.Value)
		if s == "" {
			return true
		}
		_, port, err := net.SplitHostPort(s)
		if err != nil {
			return false
		}
		if !validatePort(port) {
			return false
		}
	}
	return true
}

func validateServiceName(s string) bool {
	if len(s) < 1 || len(s) > 15 {
		return false
	}
	if s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	if strings.Contains(s, "--") {
		return false
	}
	hasLetter := false
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			hasLetter = true
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		return false
	}
	return hasLetter
}

func validatePort(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return validateServiceName(s)
	}
	return n >= 0 && n <= 65535
}
