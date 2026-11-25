//go:build ruleguard

package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func boolCompare(m dsl.Matcher) {
	m.Match(`$x == true`).Report(`omit the comparison with true`)
}
