---
section: Changed
---

## en

- The vxtest conformance suite now covers `-race` (clean and racy), `-fuzz` with `-fuzztime`, `-coverprofile`, `-cpuprofile` and `-memprofile`, `-json` with `-v`, `-run` and `-failfast`, `-count` and `-shuffle`, and compares the failing tests and the profile files with `go test`, not only the failing packages; the `-race` scenarios are skipped, with the reason, on a runner without cgo. Refs #198, #276.

## pt-br

- A suíte de conformidade do vxtest agora cobre `-race` (limpo e com corrida), `-fuzz` com `-fuzztime`, `-coverprofile`, `-cpuprofile` e `-memprofile`, `-json` com `-v`, `-run` e `-failfast`, `-count` e `-shuffle`, e compara os testes que falham e os arquivos de perfil com o `go test`, não só os pacotes que falham; os cenários de `-race` são pulados, com o motivo, em um runner sem cgo. Refs #198, #276.
