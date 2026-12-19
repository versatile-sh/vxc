package samples

import (
	"fmt"
	"os"
)

func main() {
	err := os.WriteFile(sharedPath, []byte("This is some data"), 0600)
	if err != nil {
		fmt.Println("Error while writing!")
	}
}
