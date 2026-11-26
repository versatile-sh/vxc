package typeparams

import "go/types"

// IsTypeParam reports whether t, after unaliasing, is a type parameter.
func IsTypeParam(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.TypeParam)
	return ok
}
