package foo

var DoWork func()

func regularName(f int) { DoWork() } //@ diag("regularName - f is unused")

func noName(int) { DoWork() }

func underscoreName(_ int) { DoWork() }

func zeroSizeStruct(f struct{}) { DoWork() }

func zeroSizeArray(f [0]bool) { DoWork() }
