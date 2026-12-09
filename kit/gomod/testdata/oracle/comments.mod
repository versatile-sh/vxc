// Header comment.
//
// Deprecated: first paragraph
// continues here
//
// Deprecated: second is ignored
module example.com/comments // trailing module comment

go 1.22 // the go line

// all of these
retract (
	v1.0.0
	// own reason
	v1.1.0

	v1.2.0
	v1.3.0 // trailing reason
)

require ( // header comment
	// before a
	example.com/a v1.0.0 // indirect

	// before b
	example.com/b v1.0.0
	// dangling
) // closing comment

// before a single require
require example.com/c v1.0.0 // indirect
// trailing file comment
