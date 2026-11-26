package importasset

import (
	e "errors"    // want `import "errors" imported as "e" but must be "" according to config`
	"fmt"         // want `import "fmt" imported without alias but must be with alias "format" according to config`
	tt "net/http" // want `import "net/http" imported as "tt" but must be "nethttp" according to config`
	str "strings" // want `import "strings" has alias "str" which is not part of config`
)

var (
	_ = e.New
	_ = fmt.Sprint
	_ = tt.Get
	_ = str.ToUpper
)
