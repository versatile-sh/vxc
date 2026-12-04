package pkg

// https://staticcheck.dev/issues/1333

func normal1()     {}           //@ used("normal1", false), diag("func normal1 is unused")
func normal2()     {}           //@ used("normal2", true)
func normal3() int { return 0 } //@ used("normal3", false), diag("func normal3 is unused")
func normal4() int { return 0 } //@ used("normal4", true)
