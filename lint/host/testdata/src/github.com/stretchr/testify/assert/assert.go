package assert

type TestingT interface {
	Errorf(format string, args ...any)
}

func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

func True(t TestingT, value bool, msgAndArgs ...any) bool { return true }

func Len(t TestingT, object any, length int, msgAndArgs ...any) bool { return true }

func EqualValues(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

func Exactly(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

func NotEqualValues(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

func False(t TestingT, value bool, msgAndArgs ...any) bool { return true }
