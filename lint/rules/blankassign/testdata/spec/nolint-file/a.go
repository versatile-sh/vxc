//nolint:dogsled
package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func F() {
	_, _, _, _ = four()
}
