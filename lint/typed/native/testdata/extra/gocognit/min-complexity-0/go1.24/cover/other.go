package cover

func PongExternal(n int) int {
	if n <= 0 {
		return 0
	}
	return PingExternal(n-1) + 1
}
