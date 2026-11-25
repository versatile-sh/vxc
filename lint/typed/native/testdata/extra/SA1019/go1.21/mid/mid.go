// Package mid hands out values of lib's types, so that a package can use them without importing lib.
package mid

import "example.com/lib"

var V lib.T

func Get() *lib.T { return &V }

func Iface() lib.I { return nil }

type Wrap struct{ lib.T }

func Box() lib.Generic[string] { return lib.Generic[string]{} }
