package shapes

import (
	"bytes"
	"fmt"
	f "fmt"
	"io"
	"log"
	stdlog "log"
	"os"
	"testing"

	myfmt "example.com/other/fmt"
)

func parens(w io.Writer) {
	(fmt.Print)(fmt.Sprintf("%d", 1))
	fmt.Print((fmt.Sprintf("%d", 1)))
	(fmt.Print)(((fmt.Sprintf)("%d", 1)))
	fmt.Println(fmt.Sprintf(("x")))
	fmt.Println(fmt.Sprintf(("%d"), 1))
	fmt.Println((fmt.Sprintf)(("%d"), 1))
	fmt.Fprint((w), (fmt.Sprintf("%d", 1)))
	(fmt.Fprintln)(w, fmt.Sprintf(`%d`, 1))
	_ = (fmt.Sprint)(fmt.Sprintf("%d", 1))
	_ = fmt.Sprintln((fmt.Sprintf(("%d"), 1)))
}

func aliases(w io.Writer) {
	f.Print(f.Sprintf("%d", 1))
	f.Println(fmt.Sprintf("%d", 1))
	fmt.Fprintln(w, f.Sprintf("%d", 1))
	myfmt.Print(myfmt.Sprintf("%d", 1))
	myfmt.Print(fmt.Sprintf("%d", 1))
	fmt.Print(myfmt.Sprintf("%d", 1))
	stdlog.Print(fmt.Sprintf("%d", 1))
	stdlog.Println(f.Sprintf("%d", 1))
}

const format = "%d"

func arity(w io.Writer, xs []any, arg string) {
	fmt.Print(fmt.Sprintf("a"), "b")
	fmt.Print("a", fmt.Sprintf("b"))
	fmt.Fprint(w, "a", fmt.Sprintf("b"))
	fmt.Fprint(w, fmt.Sprintf("b"), "a")
	fmt.Fprintln(w, fmt.Sprintf(arg))
	fmt.Fprintln(w, fmt.Sprintf(format, 1))
	fmt.Println(fmt.Sprintf("%d"+"%d", 1, 2))
	fmt.Sprintln(fmt.Sprintf(format))
	fmt.Print(fmt.Sprintf("%d %d", xs...))
	fmt.Print(fmt.Sprintf(arg, xs...))
	fmt.Println(fmt.Sprintf("%d %d", xs...))
	fmt.Print(fmt.Sprint("a"))
	fmt.Print(fmt.Sprintln("a"))
	fmt.Printf(fmt.Sprintf("%d", 1))
	fmt.Fprint(os.Stderr, fmt.Sprintf("%d", 1))
	fmt.Fprintf(w, fmt.Sprintf("%d", 1))
	fmt.Errorf(fmt.Sprintf("%d", 1))
	log.Printf(fmt.Sprintf("%d", 1))
	log.Print(fmt.Sprintf("a"), "b")
	log.Fatal("a", fmt.Sprintf("b"))
	log.Output(1, fmt.Sprintf("b"))
}

func statements(w io.Writer) string {
	defer fmt.Print(fmt.Sprintf("%d", 1))
	go log.Print(fmt.Sprintf("%d", 1))
	defer func() { log.Panic(fmt.Sprintf("%d", 1)) }()
	x := fmt.Sprint(fmt.Sprintf("%d", 1))
	if s := fmt.Sprintln(fmt.Sprintf("%d\n", 1)); s != "" {
		fmt.Print(fmt.Sprintf(fmt.Sprint(fmt.Sprintf("%d", 1)), 1))
	}
	return fmt.Sprint(fmt.Sprintf(x)) + fmt.Sprint(
		fmt.Sprintf(
			"%d",
			1,
		),
	)
}

func Sprintf(string, ...any) string { return "" }

type printer struct{}

func (printer) Print(...any)                  {}
func (printer) Printf(string, ...any)         {}
func (printer) Error(...any)                  {}
func (printer) Errorf(string, ...any)         {}
func (printer) Sprintf(string, ...any) string { return "" }

func lookalikes(p printer, buf *bytes.Buffer) {
	fmt.Print(Sprintf("%d", 1))
	fmt.Print(p.Sprintf("%d", 1))
	p.Print(fmt.Sprintf("%d", 1))
	p.Error(fmt.Sprintf("%d", 1))
	log := p
	log.Print(fmt.Sprintf("%d", 1))
	print := fmt.Print
	print(fmt.Sprintf("%d", 1))
	sprintf := fmt.Sprintf
	fmt.Print(sprintf("%d", 1))
	lp := stdlog.Print
	lp(fmt.Sprintf("%d", 1))
	buf.WriteString(fmt.Sprintf("%d", 1))
	{
		fmt := p
		fmt.Print(fmt.Sprintf("%d", 1))
	}
}

type embedsLogger struct{ *log.Logger }

type ownPrintf struct{ *log.Logger }

func (ownPrintf) Printf(string, ...any) {}

type ownPrint struct{ *log.Logger }

func (ownPrint) Print(...any) {}

type deep struct{ embedsLogger }

type holder struct {
	l  *log.Logger
	ls []*log.Logger
	t  *testing.T
	tb testing.TB
}

func (h holder) logger() *log.Logger { return h.l }

func loggers(l *log.Logger, lv log.Logger, e embedsLogger, o ownPrintf, op ownPrint, d deep, h holder, lp **log.Logger) {
	(l).Print(fmt.Sprintf("%d", 1))
	(l.Print)(fmt.Sprintf("%d", 1))
	lv.Print(fmt.Sprintf("%d", 1))
	(&lv).Println(fmt.Sprintf("%d", 1))
	e.Print(fmt.Sprintf("%d", 1))
	e.Logger.Fatalln(fmt.Sprintf("%d", 1))
	o.Print(fmt.Sprintf("%d", 1))
	o.Panic(fmt.Sprintf("%d", 1))
	op.Print(fmt.Sprintf("%d", 1))
	op.Println(fmt.Sprintf("%d", 1))
	d.Panicln(fmt.Sprintf("%d", 1))
	d.embedsLogger.Print(fmt.Sprintf("%d", 1))
	h.l.Print(fmt.Sprintf("%d", 1))
	h.ls[0].Fatal(fmt.Sprintf("%d", 1))
	h.logger().Print(fmt.Sprintf("%d", 1))
	(*lp).Print(fmt.Sprintf("%d", 1))
	log.Default().Print(fmt.Sprintf("%d", 1))
	log.New(os.Stderr, "", 0).
		Println(fmt.Sprintf("%d", 1))
	h.
		l.
		Print(fmt.Sprintf("%d", 1))
	l.Print(fmt.Sprintf("a"), "b")
	l.Printf(fmt.Sprintf("%d", 1))
	l.Output(1, fmt.Sprintf("%d", 1))
	(*log.Logger).Print(l, fmt.Sprintf("%d", 1))
}

type embedsT struct{ *testing.T }

type embedsTB struct{ testing.TB }

type wrapsTB interface{ testing.TB }

type ownTB interface {
	Error(...any)
	Errorf(string, ...any)
}

type narrowTB interface{ Error(...any) }

func tests(t *testing.T, b *testing.B, f *testing.F, tb testing.TB, et embedsT, etb embedsTB, w wrapsTB, o ownTB, n narrowTB, h holder, anon interface {
	Error(...any)
	Errorf(string, ...any)
}) {
	t.Error(fmt.Sprintf("%d", 1))
	(t).Fatal((fmt.Sprintf("%d", 1)))
	(t.Log)(fmt.Sprintf("%d", 1))
	b.Skip(fmt.Sprintf("%d", 1))
	f.Error(fmt.Sprintf("%d", 1))
	f.Fatal(fmt.Sprintf("%d", 1))
	tb.Log(fmt.Sprintf("%d", 1))
	et.Error(fmt.Sprintf("%d", 1))
	et.T.Error(fmt.Sprintf("%d", 1))
	etb.Skip(fmt.Sprintf("%d", 1))
	etb.TB.Skip(fmt.Sprintf("%d", 1))
	w.Error(fmt.Sprintf("%d", 1))
	o.Error(fmt.Sprintf("%d", 1))
	n.Error(fmt.Sprintf("%d", 1))
	anon.Error(fmt.Sprintf("%d", 1))
	h.t.Error(fmt.Sprintf("%d", 1))
	h.tb.Fatal(fmt.Sprintf("%d", 1))
	t.Error(fmt.Sprintf("a"), "b")
	t.Errorf(fmt.Sprintf("%d", 1))
	t.Skipf(fmt.Sprintf("%d", 1))
	t.Logf(fmt.Sprintf("%d", 1))
	t.Run("x", func(t *testing.T) { t.Fatal(fmt.Sprintf("%d", 1)) })
	tb.Helper()
	testing.TB.Error(tb, fmt.Sprintf("%d", 1))
	(*testing.T).Error(t, fmt.Sprintf("%d", 1))
}

func generic[T testing.TB, L interface {
	Print(...any)
	Printf(string, ...any)
}, P interface {
	*testing.T | *testing.B
	Error(...any)
	Errorf(string, ...any)
}](t T, l L, p P) {
	t.Error(fmt.Sprintf("%d", 1))
	t.Fatal(fmt.Sprintf("%d", 1))
	l.Print(fmt.Sprintf("%d", 1))
	p.Error(fmt.Sprintf("%d", 1))
}

func instantiated[T any](T, ...any) {}

func instances() {
	instantiated[int](1, fmt.Sprintf("%d", 1))
	fmt.Print(fmt.Sprintf("%v", instantiated[int]))
}
