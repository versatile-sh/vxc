package p

import (
	"log"

	"github.com/sirupsen/logrus"
	"github.com/versatile-sh/go-versatile/service"
)

// Log writes.
func Log() {
	log.Println(logrus.Info, service.Pool)
}
