package samples

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	dataDir  = "/var/lib/demo"
	dataFile = dataDir + "/demo2"
)

func main() {
	err := os.WriteFile(dataFile, []byte("This is some data"), 0600)
	if err != nil {
		fmt.Println("Error while writing!")
	}
	err = os.WriteFile(filepath.Join(dataDir, "demo2"), []byte("This is some data"), 0600)
	if err != nil {
		fmt.Println("Error while writing!")
	}
}
