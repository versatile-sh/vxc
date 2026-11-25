package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func SameLine() {
	_, _, _, _ = four() //nolint:dogsled
	_, _, _, _ = four() //nolint
	_, _, _, _ = four() //nolint:all
	_, _, _, _ = four() //nolint:dogsled // reason
	_, _, _, _ = four() //nolint:govet
	_, _, _, _ = four() //nolint:govet,dogsled
	_, _, _, _ = four() // nolint:dogsled
	_, _, _, _ = four() //nolint: dogsled
}

func PreviousLine() {
	//nolint:dogsled
	_, _, _, _ = four()
	_, _, _, _ = four()
}

//nolint:dogsled
func WholeFunction() {
	_, _, _, _ = four()
	_, _, _, _ = four()
}

func Statement() {
	//nolint:dogsled
	_, _, _, _ = four()

	//nolint:dogsled

	_, _, _, _ = four()
}

func Multiline() {
	_,
		_,
		_,
		_ = four() //nolint:dogsled
	_,
		_,
		_,
		_ = four()
	_, //nolint:dogsled
		_,
		_,
		_ = four()
}

func Other() {
	_, _, _, _ = four() //nolint:unused
	_, _, _, _ = four() //nolint:Dogsled
}
