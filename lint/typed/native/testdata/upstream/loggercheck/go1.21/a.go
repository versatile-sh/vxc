package loggercheck

import "log/slog"

func F() {
	slog.Info("msg", "key")       //@ diag("odd number of arguments passed as key-value pairs for logging")
	slog.Warn("msg", "k", 1, "j") //@ diag("odd number of arguments passed as key-value pairs for logging")
	slog.Error("msg", "b")        //@ diag("odd number of arguments passed as key-value pairs for logging")
	new(L0).Infow("msg")
	new(L1).Infow("msg")
	new(L2).Infow("msg")
	new(L3).Infow("msg")
	new(L4).Infow("msg")
	new(L5).Infow("msg")
	new(L6).Infow("msg")
	new(L7).Infow("msg")
	new(L8).Infow("msg")
	new(L9).Infow("msg")
	new(L10).Infow("msg")
	new(L11).Infow("msg")
	new(L12).Infow("msg")
	new(L13).Infow("msg")
	new(L14).Infow("msg")
	new(L15).Infow("msg")
	new(L16).Infow("msg")
	new(L17).Infow("msg")
	new(L18).Infow("msg")
	new(L19).Infow("msg")
	new(L20).Infow("msg")
	new(L21).Infow("msg")
	new(L22).Infow("msg")
	new(L23).Infow("msg")
	new(L24).Infow("msg")
	new(L25).Infow("msg")
	new(L26).Infow("msg")
	new(L27).Infow("msg")
	new(L28).Infow("msg")
	new(L29).Infow("msg")
	new(L30).Infow("msg")
	new(L31).Infow("msg")
	new(L32).Infow("msg")
	new(L33).Infow("msg")
	new(L34).Infow("msg")
	new(L35).Infow("msg")
	new(L36).Infow("msg")
	new(L37).Infow("msg")
	new(L38).Infow("msg")
	new(L39).Infow("msg")
}

type L0 struct{}

func (*L0) Infow(msg string, keysAndValues ...any) {}

type L1 struct{}

func (*L1) Infow(msg string, keysAndValues ...any) {}

type L2 struct{}

func (*L2) Infow(msg string, keysAndValues ...any) {}

type L3 struct{}

func (*L3) Infow(msg string, keysAndValues ...any) {}

type L4 struct{}

func (*L4) Infow(msg string, keysAndValues ...any) {}

type L5 struct{}

func (*L5) Infow(msg string, keysAndValues ...any) {}

type L6 struct{}

func (*L6) Infow(msg string, keysAndValues ...any) {}

type L7 struct{}

func (*L7) Infow(msg string, keysAndValues ...any) {}

type L8 struct{}

func (*L8) Infow(msg string, keysAndValues ...any) {}

type L9 struct{}

func (*L9) Infow(msg string, keysAndValues ...any) {}

type L10 struct{}

func (*L10) Infow(msg string, keysAndValues ...any) {}

type L11 struct{}

func (*L11) Infow(msg string, keysAndValues ...any) {}

type L12 struct{}

func (*L12) Infow(msg string, keysAndValues ...any) {}

type L13 struct{}

func (*L13) Infow(msg string, keysAndValues ...any) {}

type L14 struct{}

func (*L14) Infow(msg string, keysAndValues ...any) {}

type L15 struct{}

func (*L15) Infow(msg string, keysAndValues ...any) {}

type L16 struct{}

func (*L16) Infow(msg string, keysAndValues ...any) {}

type L17 struct{}

func (*L17) Infow(msg string, keysAndValues ...any) {}

type L18 struct{}

func (*L18) Infow(msg string, keysAndValues ...any) {}

type L19 struct{}

func (*L19) Infow(msg string, keysAndValues ...any) {}

type L20 struct{}

func (*L20) Infow(msg string, keysAndValues ...any) {}

type L21 struct{}

func (*L21) Infow(msg string, keysAndValues ...any) {}

type L22 struct{}

func (*L22) Infow(msg string, keysAndValues ...any) {}

type L23 struct{}

func (*L23) Infow(msg string, keysAndValues ...any) {}

type L24 struct{}

func (*L24) Infow(msg string, keysAndValues ...any) {}

type L25 struct{}

func (*L25) Infow(msg string, keysAndValues ...any) {}

type L26 struct{}

func (*L26) Infow(msg string, keysAndValues ...any) {}

type L27 struct{}

func (*L27) Infow(msg string, keysAndValues ...any) {}

type L28 struct{}

func (*L28) Infow(msg string, keysAndValues ...any) {}

type L29 struct{}

func (*L29) Infow(msg string, keysAndValues ...any) {}

type L30 struct{}

func (*L30) Infow(msg string, keysAndValues ...any) {}

type L31 struct{}

func (*L31) Infow(msg string, keysAndValues ...any) {}

type L32 struct{}

func (*L32) Infow(msg string, keysAndValues ...any) {}

type L33 struct{}

func (*L33) Infow(msg string, keysAndValues ...any) {}

type L34 struct{}

func (*L34) Infow(msg string, keysAndValues ...any) {}

type L35 struct{}

func (*L35) Infow(msg string, keysAndValues ...any) {}

type L36 struct{}

func (*L36) Infow(msg string, keysAndValues ...any) {}

type L37 struct{}

func (*L37) Infow(msg string, keysAndValues ...any) {}

type L38 struct{}

func (*L38) Infow(msg string, keysAndValues ...any) {}

type L39 struct{}

func (*L39) Infow(msg string, keysAndValues ...any) {}
