---
section: Fixed
---

## en

- `run.tests` and `issues.uniq-by-line` of a `.golangci.yml` take the same loose booleans as golangci-lint 2.15.0 and exit 3 on the values it refuses: `run.tests: 0`, `"false"`, `"F"` or `""` now drops the test files and `uniq-by-line: 0` or `""` reports every finding, where both were read as the default; `"0x1"`, `yes`, `no`, `[]` and `{}` stop the run with `<key> must be true or false` instead of being ignored. Each key matches the peer on 22 of 22 values, from 11 of 22.

## pt-br

- `run.tests` e `issues.uniq-by-line` de um `.golangci.yml` aceitam os mesmos booleanos soltos que o golangci-lint 2.15.0 e saem com 3 nos valores que ele recusa: `run.tests: 0`, `"false"`, `"F"` ou `""` agora descarta os arquivos de teste e `uniq-by-line: 0` ou `""` informa todos os achados, onde ambos eram lidos como o padrão; `"0x1"`, `yes`, `no`, `[]` e `{}` interrompem a execução com `<chave> must be true or false` em vez de serem ignorados. Cada chave coincide com o par em 22 de 22 valores, de 11 de 22.
