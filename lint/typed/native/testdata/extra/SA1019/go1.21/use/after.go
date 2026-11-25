package use

import "example.com/lib"

// Deprecated: a deprecated function may use deprecated things.
func deprecatedUser() {
	lib.Old()
	_ = lib.T{F: 1}
	func() { lib.Old() }()
}

var afterDeprecated = lib.V1

type afterDeprecatedType struct{ f lib.G1 }

func notDeprecated() {
	lib.Old()
}

var afterNotDeprecated = lib.V1

type receiver struct{}

// Deprecated: so is this method.
func (receiver) method() {
	lib.Old()
}

var afterMethod = lib.V2

func (receiver) other() {
	lib.Old()
}

// Deprecated: init too.
func init() {
	lib.Old()
}
