package samples

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	demoPath = "/tmp/demo2"
	tmpDir   = "/var/tmp"
)

func main() {
	f, err := os.Create(demoPath) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
	if err != nil {
		fmt.Println("Error while writing!")
	} else if err = f.Close(); err != nil {
		fmt.Println("Error while closing!")
	}
	err = os.WriteFile(tmpDir+"/demo2", []byte("This is some data"), 0600) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
	if err != nil {
		fmt.Println("Error while writing!")
	}
	err = os.WriteFile(filepath.Join(tmpDir, "demo2"), []byte("This is some data"), 0600) //@ diag("G303: File creation in shared tmp directory without using ioutil.Tempfile")
	if err != nil {
		fmt.Println("Error while writing!")
	}
}
