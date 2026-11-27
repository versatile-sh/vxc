package tickcobra

import (
	"time"

	_ "example.com/tickcobra/cobra"
)

func Run() { _ = time.Tick(0) }
