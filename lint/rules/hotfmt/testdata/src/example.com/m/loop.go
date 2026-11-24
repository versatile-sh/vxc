package m

import (
	"fmt"
	"io"
	"strings"
)

type T struct{}

func lines(w io.Writer, ns []int, ss []string) []string {
	var out []string
	var b []byte
	for i, n := range ns {
		fmt.Fprintf(w, "---\n")                     // want `fmt.Fprintf with a constant format and no argument parses the format on every iteration; use io.WriteString`
		out = append(out, fmt.Sprintf("header"))    // want `use the string itself`
		out = append(out, fmt.Sprintf("%d", n))     // want `strconv.Itoa`
		out = append(out, fmt.Sprintf("%s", ss[i])) // want `String or Error method`
		b = fmt.Appendf(b, "\n")                    // want `use append`
		out = append(out, fmt.Sprintf("%d/%d", i, n))
		out = append(out, fmt.Sprintf("100%%"))
		fmt.Fprintf(w, "%v\n", n)
		out = append(out, fmt.Sprint(n))
	}
	args := []any{1}
	for range 2 {
		out = append(out, fmt.Sprintf("%d", args...))
	}
	_ = fmt.Sprintf("once")
	return out
}

func (T) Method(n int) string {
	return fmt.Sprint(n) // want `fmt.Sprint in the hot function T.Method formats through reflection`
}

func hotFunc(w io.Writer, k string) {
	fmt.Fprintf(w, "%s:%d\n", k, len(k)) // want `fmt.Fprintf in the hot function hotFunc`
	_ = strings.ToUpper(k)
}

func cold(n int) string {
	return fmt.Sprint(n)
}

func stack(w io.Writer, frames []string) {
	for i, f := range frames {
		fmt.Fprintf(w, "%s\n", f)
		if i > 3 {
			fmt.Fprintf(w, "(rest elided)\n")
			break
		}
	}
	for _, f := range frames {
		if f == "" {
			return
		}
		fmt.Fprintf(w, "--\n") // want `io.WriteString`
	}
}
