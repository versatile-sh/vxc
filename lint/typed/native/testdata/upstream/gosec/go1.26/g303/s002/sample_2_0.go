package samples

import (
	"fmt"
	"os"
)

func main() {
	err := os.WriteFile(sharedPath, []byte("This is some data"), 0600) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
	if err != nil {
		fmt.Println("Error while writing!")
	}
}
