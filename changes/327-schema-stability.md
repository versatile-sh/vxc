---
section: Added
---

## en

- Every machine-readable vxtest output now carries its schema and version: `vxtest.plan/v1` (`-format json` dry run), `vxtest.summary/v1` (last line of `-format agent`), `vxtest.run/v1` (`vxtest last -format json`), `vxtest.trace/v1` (`-trace`) and `vxtest.junit/v1` (the `vxtest.schema` property of the JUnit `testsuites` element), next to the existing `vxtest.report/v1`. A JSON Schema for each is in `docs/`, tests check real output against it and fail on a removed or retyped field, and a snapshot of `vxtest -h` fails on a removed or renamed flag without a deprecation entry. The promise is on the new Compatibility page.

## pt-br

- Toda saída do vxtest legível por máquina agora traz o seu schema e versão: `vxtest.plan/v1` (dry run com `-format json`), `vxtest.summary/v1` (última linha de `-format agent`), `vxtest.run/v1` (`vxtest last -format json`), `vxtest.trace/v1` (`-trace`) e `vxtest.junit/v1` (propriedade `vxtest.schema` do elemento `testsuites` do JUnit), ao lado do `vxtest.report/v1` que já existia. Um JSON Schema de cada fica em `docs/`, testes conferem a saída real contra ele e falham com um campo removido ou de tipo alterado, e um snapshot de `vxtest -h` falha com uma flag removida ou renomeada sem entrada de descontinuação. A promessa está na nova página Compatibilidade.
