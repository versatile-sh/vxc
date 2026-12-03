package versions

// named constants, to avoid misspelling.
const (
	Go1_17 = "go1.17"
	Go1_18 = "go1.18"
	Go1_19 = "go1.19"
	Go1_20 = "go1.20"
	Go1_21 = "go1.21"
	Go1_22 = "go1.22"
	Go1_23 = "go1.23"
	Go1_24 = "go1.24"
	Go1_25 = "go1.25"
	Go1_26 = "go1.26"
	Go1_27 = "go1.27"
)

// Future is an invalid unknown Go version sometime in the future. Do not use directly with Compare.
const Future = ""

// AtLeast reports whether the file version v comes after a Go release.
func AtLeast(v, release string) bool {
	if v == Future {
		return true
	}
	return Compare(Lang(v), Lang(release)) >= 0
}

// Before reports whether the file version v is strictly before a Go release.
func Before(v, release string) bool {
	if v == Future {
		return false
	}
	return Compare(Lang(v), Lang(release)) < 0
}
