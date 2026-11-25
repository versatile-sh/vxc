package lib

import "testing"

type Holder struct{ T *testing.T }

func Get() *testing.T { return nil }
