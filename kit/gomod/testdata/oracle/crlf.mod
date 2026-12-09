module example.com/crlf

go 1.22

require (
	example.com/a v1.0.0 // indirect
	example.com/b v1.2
)

retract v0.1.0 // oops
