package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func F() {
//line a.go:3:7
	_, _, _, _ = four()
}
