package directives

//lint:ignore U1000 kept for later
func ignored() {}

//lint:ignore SA4006,U1000 two checks
type ignoredType struct {
	field int
}

func (ignoredType) method() {}

//lint:ignore SA4006 another check
func notIgnored() {}

//lint:ignore U1000
func noReason() {}

//lint:ignore
func noArguments() {}

func trailing() {} //lint:ignore U1000 on the same line

type holder struct {
	//lint:ignore U1000 a field
	kept int
	lost int
}

func UseHolder() holder { return holder{} }

//nolint:unused
func nolinted() {}
