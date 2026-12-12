---
section: Added
---

## en

- The in-process entry point of vxtest takes its environment explicitly: `app.Test(app.WithEnv(ctx, env), dir, args, stdout, stderr)` reads that environment, and starts `go env`, `go list`, `go test`, `git` and every test binary with it, instead of `os.Environ`, which it never reads or changes. Two concurrent calls with different environments give each the result it would give alone. The command line passes the process environment as before.

## pt-br

- O ponto de entrada em processo do vxtest recebe o ambiente de forma explícita: `app.Test(app.WithEnv(ctx, env), dir, args, stdout, stderr)` lê esse ambiente e inicia `go env`, `go list`, `go test`, `git` e cada binário de teste com ele, em vez de `os.Environ`, que nunca lê nem altera. Duas chamadas concorrentes com ambientes diferentes dão a cada uma o resultado que ela daria sozinha. A linha de comando passa o ambiente do processo como antes.
