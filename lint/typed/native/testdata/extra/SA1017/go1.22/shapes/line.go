package shapes

import (
	"os"
	"os/signal"
)

//line generated.y:10
func moved() {
	signal.Notify(make(chan os.Signal))
}
