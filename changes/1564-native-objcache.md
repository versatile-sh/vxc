---
section: Changed
---

## en

- The native test build (`-build native`) keeps the test variants it compiles (`p [p.test]`, `p_test`, the test main) in the vxtest cache, keyed by the compiler, the flags, the source contents and the export data of every import, and reuses them when the kept test binary misses. A dependency whose body changed but whose export data did not still reuses them, as in go. Every native compile now trims its work directory as `go test` does, so test-main frames print as `_testmain.go`. Coverage and fuzz builds still compile every time. Refs #1564, #1537.

## pt-br

- O build nativo de teste (`-build native`) guarda no cache do vxtest as variantes de teste que compila (`p [p.test]`, `p_test`, o test main), com chave pelo compilador, pelas flags, pelo conteúdo dos fontes e pelos dados de exportação de cada import, e as reaproveita quando o binário de teste guardado não serve. Uma dependência cujo corpo mudou mas cujos dados de exportação não mudaram continua reaproveitando, como no go. Toda compilação nativa agora apara o diretório de trabalho como o `go test`, então os frames do test main aparecem como `_testmain.go`. Builds de cobertura e de fuzz continuam compilando sempre. Refs #1564, #1537.
