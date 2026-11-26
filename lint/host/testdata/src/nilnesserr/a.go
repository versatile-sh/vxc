package nilnesserr

func do() error { return nil }

func do2() error { return nil }

func F() error {
	err1 := do()
	if err1 != nil {
		return err1
	}
	err2 := do2()
	if err2 != nil {
		return err1 // want `return a nil value error after check error`
	}
	return nil
}
