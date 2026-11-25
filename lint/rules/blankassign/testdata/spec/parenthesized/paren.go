package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func A() {
	(_), (_), (_), _ = four()
	(_), (_), _ = four()
	_, _, _ = four()
}
