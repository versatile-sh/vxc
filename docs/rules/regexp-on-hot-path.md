# regexp-on-hot-path

## Why

`regexp.MustCompile` builds a program from the pattern each time it is called, and `regexp.MatchString` compiles before it matches. Inside a loop with a constant pattern, that work is the same on every iteration: compile once, before the loop or in a package-level variable.

A compiled regular expression still costs far more per match than a byte or prefix check. In code that runs per file, per line or per comment, the match can dominate the profile; a prefix check before it, or a hand-written byte matcher, removes most of that time. The rule cannot know which functions run that often, so `hot` names them, from a CPU profile: every regexp call there is reported, and so is a method call on a package-level regexp variable of the same file, `re.MatchString(s)` or `re().MatchString(s)` for a `sync.OnceValue`.

Patterns built at run time (a list of user patterns compiled in a loop) are not reported unless the function is hot. Calls in a function literal, in test files and in generated files are not reported. staticcheck's SA6000 reports `regexp.Match*` in a loop with type information; this rule needs no build, also reports `Compile` and `MustCompile`, and reads the hot list.

The examples below run with `hot: [example.com/m/hot, example.com/m.T.Method, example.com/m.hotFunc]`.

## Examples

- incorrect: lint/rules/hotregexp/testdata/src/example.com/m/loop.go
- correct: lint/rules/hotregexp/testdata/src/example.com/m/fine.go

## Options

```yaml
options:
  regexp-on-hot-path:
    hot:
      - example.com/m/internal/scan            # every function of the package
      - example.com/m/rules.checkComment       # one function
      - example.com/m/rules.checker.file       # one method
```
