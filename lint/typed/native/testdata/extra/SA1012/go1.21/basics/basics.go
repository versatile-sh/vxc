package basics

import "unsafe"

type pointer = *int

type self = unsafe.Pointer

func raw(p unsafe.Pointer) {}

func aliased(p pointer) {}

func renamed(p self) {}

func caller() {
	raw(nil)
	aliased(nil)
	renamed(nil)
}
