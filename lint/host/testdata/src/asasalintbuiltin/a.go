package asasalintbuiltin

type logger struct{}

func (logger) Printf(format string, args ...interface{}) {}

func Call(log logger, args []interface{}) {
	log.Printf("x", args) // want `pass \[\]any as any to func log.Printf`
}
