package require

type TestingT interface {
	Errorf(format string, args ...any)
}

func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any) {}
