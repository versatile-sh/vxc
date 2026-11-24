package unconvert

func Same(n int) int {
	return int(n) // want `unnecessary conversion`
}
