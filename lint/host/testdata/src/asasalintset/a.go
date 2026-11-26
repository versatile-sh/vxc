package asasalintset

func Any(args ...interface{}) {}

func Wrapf(format string, args ...interface{}) {}

func Print(args ...interface{}) {}

func Call(args []interface{}) {
	Any(args)
	Wrapf("x", args)
	Print(args) // want `pass \[\]any as any to func Print`
}
