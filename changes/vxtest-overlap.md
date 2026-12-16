---
section: Added
---

## en

- `vxtest -overlap` lets packages whose recorded run mostly waited run beside the `-p` ones, within the cores, the free memory (a container's limit counts) and at most 16 extra packages. A package that fails beside them runs again without them; when it then passes, its output names the tests as flaky. Off by default.

## pt-br

- `vxtest -overlap` deixa pacotes cuja execução registrada quase só esperou rodarem ao lado dos `-p`, dentro dos núcleos, da memória livre (o limite de um contêiner conta) e de no máximo 16 pacotes extras. Um pacote que falha ao lado deles roda de novo sem eles; quando então passa, a saída nomeia os testes como instáveis. Desligado por padrão.
