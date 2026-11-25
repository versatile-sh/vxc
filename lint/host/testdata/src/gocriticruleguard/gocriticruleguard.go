package gocriticruleguard

func F(b bool) bool {
	return b == true // want "ruleguard: omit the comparison with true"
}
