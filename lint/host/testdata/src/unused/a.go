package unused

func used() int { return 1 }

func dead() {} // want "func dead is unused"

type gone struct{} // want "type gone is unused"

const quiet = 1 // want "const quiet is unused"

// Exported is used by being exported.
func Exported() int { return used() }
