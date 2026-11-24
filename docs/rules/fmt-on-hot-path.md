# fmt-on-hot-path

## Why

`fmt` parses its format and formats each argument through reflection on every call. In a loop, `fmt.Sprintf("header")`, `fmt.Fprintf(w, "---\n")` and `fmt.Appendf(b, "\n")` repeat that for a text that never changes (use the string, `io.WriteString` or `append`), and `fmt.Sprintf("%d", n)` or `fmt.Sprintf("%s", s)` pay for reflection where `strconv.Itoa` or the value itself gives the same text.

In code that runs per node or per finding, any `fmt` call adds up: a reporter that formats a message with no verbs, or a cache key hashed through `fmt.Fprintf`, shows in the profile. The rule cannot know which functions run that often, so `hot` names them, from a CPU profile, and every `fmt.Sprint*`, `Fprint*` and `Append*` call there is reported.

The loop findings are always true (a cheaper call gives the same text) but cost little when the loop is short, which is why the rule is off by default. A call followed by `break` or `return` in its block runs once per loop and is not reported. `fmt.Errorf` is never reported. Calls in test files and generated files are not reported. perfsprint reports the same rewrites everywhere, with type information; this rule reports them only where they repeat, and reads the hot list.

The examples below run with `hot: [example.com/m/hot, example.com/m.T.Method, example.com/m.hotFunc]`.

## Examples

- incorrect: lint/rules/hotfmt/testdata/src/example.com/m/loop.go
- correct: lint/rules/hotfmt/testdata/src/example.com/m/fine.go

## Options

```yaml
options:
  fmt-on-hot-path:
    hot:
      - example.com/m/internal/report.reporter.report
      - example.com/m/cache.sum
```
