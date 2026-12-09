---
section: Changed
---

## en

- The tests that check how vxlint compiles, checks and reuses cgo packages (the compile check, the early export, and no cgo regenerated on a second run) moved from `lint/app` into their own test package, `lint/app/cgobuild`, so they run in their own test binary beside the rest of the `lint/app` tests. Every test is unchanged.
- The test that checks a second vxlint run regenerates no cgo under the effective settings is now seven top-level tests, one per project shape, in `lint/app/cgobuild`, so each shape can be selected, timed and later moved on its own. One table still holds the shapes, and a guard test fails when a shape has no test of its name. Every check is unchanged.

## pt-br

- Os testes que verificam como o vxlint compila, checa e reaproveita pacotes cgo (a checagem de compilação, a exportação antecipada e nenhum cgo regerado numa segunda execução) saíram do `lint/app` para um pacote de teste próprio, `lint/app/cgobuild`, e rodam num binário de teste próprio, ao lado dos demais testes do `lint/app`. Todo teste continua igual.
- O teste que verifica que uma segunda execução do vxlint não regera cgo sob as configurações efetivas virou sete testes de nível superior, um por formato de projeto, em `lint/app/cgobuild`, para que cada formato possa ser selecionado, cronometrado e depois movido sozinho. Uma única tabela continua guardando os formatos, e um teste de guarda falha quando um formato não tem teste com o seu nome. Toda verificação continua igual.
