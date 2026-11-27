package typeutil

import (
	"fmt"
	"go/types"
)

// Iterator is the type the IR gives the iterator of a range loop over a map or a string.
type Iterator struct {
	elem types.Type
}

// Underlying returns the iterator itself.
func (t *Iterator) Underlying() types.Type { return t }

// String renders an Iterator as text, as WriteFunction prints it.
func (t *Iterator) String() string { return fmt.Sprintf("iterator(%s)", t.elem) }

// Elem returns the type of the elements the iterator yields.
func (t *Iterator) Elem() types.Type { return t.elem }

// NewIterator returns the iterator type for elements of type elem.
func NewIterator(elem types.Type) *Iterator {
	return &Iterator{elem: elem}
}

// DeferStack is the type of the stack of deferred calls the IR keeps for a defer inside a loop.
type DeferStack struct{}

// Underlying returns the defer stack itself.
func (t *DeferStack) Underlying() types.Type { return t }

// String renders a DeferStack as text, as WriteFunction prints it.
func (t *DeferStack) String() string { return "deferStack" }

// NewDeferStack returns the defer stack type.
func NewDeferStack() *DeferStack {
	return &DeferStack{}
}
