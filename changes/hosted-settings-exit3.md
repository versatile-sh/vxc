---
section: Fixed
---

## en

- A hosted linter's `linters.settings` entry that golangci-lint 2.15.0 refuses (`cannot parse 'linters.settings.sloglint.no-mixed-args' as bool: ...`, `sloglint: Options.NoGlobalLogger has an invalid value "nope"`) fails the run with exit 3, as it does; vxlint ran the linter with its default settings. An unknown key still runs, as it does there.

## pt-br

- Uma entrada `linters.settings` de um linter hospedado que o golangci-lint 2.15.0 recusa (`cannot parse 'linters.settings.sloglint.no-mixed-args' as bool: ...`, `sloglint: Options.NoGlobalLogger has an invalid value "nope"`) falha a execução com saída 3, como ele faz; o vxlint rodava o linter com as configurações padrão. Uma chave desconhecida continua rodando, como lá.
