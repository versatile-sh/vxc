package far

import "example.com/lib"

func far() {
	t := lib.New()
	go func() {
		t.WG.Add(1)
	}()
}
