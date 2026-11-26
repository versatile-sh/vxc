package asasalint

func Any(args ...interface{}) {}

func Wrapf(format string, args ...interface{}) {}

func Call(args []interface{}) {
	Any(args)        // want `^pass \[\]any as any to func Any func\(args \.\.\.interface\{\}\)$`
	Wrapf("x", args) // want `pass \[\]any as any to func Wrapf`
}
