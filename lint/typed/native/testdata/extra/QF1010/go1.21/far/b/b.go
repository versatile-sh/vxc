package b

import "example.com/far/a"

func far(b []byte, box a.Box) {
	a.L.Print(b)
	a.L.Println("x", b)
	box.Print(b)
	box.Logger.Fatalln(b)
	a.Print(b)
}
