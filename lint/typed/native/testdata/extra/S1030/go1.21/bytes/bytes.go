// Package bytes has the names of the standard package under another path.
package bytes

type Buffer struct{}

func (*Buffer) Bytes() []byte  { return nil }
func (*Buffer) String() string { return "" }
