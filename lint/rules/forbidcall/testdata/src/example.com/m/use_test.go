package m

import (
	"context"
	"fmt"
)

func helper() {
	fmt.Println(context.Background()) // want `use of .fmt.Println. forbidden because` `use of .context.Background. forbidden because`
}
