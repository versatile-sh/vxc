---
section: Added
---

## en

- `vxtest -build native` builds with `-tags` and with `GOFLAGS` that hold `-tags`, `-race`, `-mod`, `-modcacherw` or `-buildvcs`: dependencies are listed and built with the effective tags (the command line wins over `GOFLAGS`, as in go). Any other `GOFLAGS` build flag, such as `-gcflags` or `-trimpath`, still builds with `go test -c`. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` compila com `-tags` e com `GOFLAGS` que tragam `-tags`, `-race`, `-mod`, `-modcacherw` ou `-buildvcs`: as dependências são listadas e compiladas com as tags efetivas (a linha de comando vence o `GOFLAGS`, como no go). Qualquer outra flag de build em `GOFLAGS`, como `-gcflags` ou `-trimpath`, continua compilando com `go test -c`. Refs #1557, #1537.
