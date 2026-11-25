package m

import (
	"fmt"

	"github.com/example/dep" // want `import 'github.com/example/dep' is not allowed from list 'Main'`
)

var _ = fmt.Sprint(dep.X)
