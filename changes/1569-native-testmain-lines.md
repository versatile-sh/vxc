---
section: Fixed
---

## en

- The native test build (`-build native`) lays out the generated `_testmain.go` line for line as `go test` does, so a timeout dump or any frame in the test main prints the same line number (`_testmain.go:46`, not `:30`). Refs #1569, #1537.

## pt-br

- O build nativo de teste (`-build native`) monta o `_testmain.go` gerado linha a linha como o `go test`, então um dump de timeout ou qualquer frame do test main mostra o mesmo número de linha (`_testmain.go:46`, não `:30`). Refs #1569, #1537.
