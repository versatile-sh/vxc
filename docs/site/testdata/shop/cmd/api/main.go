// Package main starts the API.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("listening on", os.Getenv("PORT"), time.Now())
}
