package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func Multiline() {
	_,
		_,
		_,
		_ = four()
}

func Wide() {
	/* 日本語 */ _, _, _, _ = four()
}

func OneLine() { _, _, _, _ = four() }

func Tabs() {
	if true {
	}
	_, _, _, _ = four()
}

func Twice() {
	_, _, _ = four()
	_, _, _ = four()
}

func Emoji() {
	/* 🙂 */ x, _, _, _ := four()
	_ = x
}

func Same() { _, _, _ = four(); _, _, _ = four() }
