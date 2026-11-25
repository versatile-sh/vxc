package dot

import . "log"

func dottedLog(l *Logger, b []byte) {
	Print(b)
	Println("x", b)
	(Panic)(b)
	l.Print(b)
	Default().Println(b)
	Printf("%s", b)
}
