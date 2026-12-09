// Package comment, kept apart by the blank line.

// Deprecated: use example.com/new
module example.com/m

go 1.21.0

toolchain go1.22.1

godebug default=go1.21

godebug (
	panicnil=1
	x=a=b
)

require example.com/a v1.2.3

require (
	example.com/b v1.0.0 // indirect
	example.com/c v1.1 // indirect; kept for tests
	"example.com/d" v2.0.0+incompatible
	example.com/e/v2 v2.1.0+meta
	gopkg.in/yaml.v3 v3.0.1 //indirect
	example.com/f v1.0.0 // not indirect
	example.com/g v1.0.0 // indirect;
	example.com/h v1.0.0 // Indirect
)

exclude example.com/a v1.2.4

exclude (
	example.com/b v0.9.0
	example.com/b v0.9.1
)

replace example.com/a => ../a

replace (
	example.com/b v1.0.0 => example.com/b2 v1.0.1
	example.com/c => /abs/c
	example.com/e/v2 v2.1.0 => .
	example.com/f => ..
	example.com/g => D:/g
)

retract v1.0.0 // published by accident

retract [v1.1.0, v1.2.0]

retract (
	// broken build
	v0.9.0
	v0.9.1 // wrong module path
)

tool example.com/a/cmd/x

tool (
	example.com/b/cmd/y
)

ignore ./node_modules

ignore (
	./third_party
	vendor-like
)
