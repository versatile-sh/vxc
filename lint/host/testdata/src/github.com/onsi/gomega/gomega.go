package gomega

import "github.com/onsi/gomega/types"

func Expect(actual any, extra ...any) types.Assertion { return nil }
func Equal(expected any) types.GomegaMatcher          { return nil }
func BeNil() types.GomegaMatcher                      { return nil }
func BeTrue() types.GomegaMatcher                     { return nil }
func BeZero() types.GomegaMatcher                     { return nil }
func HaveLen(count int) types.GomegaMatcher           { return nil }
func HaveOccurred() types.GomegaMatcher               { return nil }
