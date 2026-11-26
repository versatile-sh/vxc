package asasalint

func helper(args []interface{}) {
	Any(args) // want `pass \[\]any as any to func Any`
}
