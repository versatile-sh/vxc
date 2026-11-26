---
section: Fixed
---

## en

- A version 1 golangci-lint config read with `output.uniq-by-line: false` now reports every finding on a line, as golangci-lint 1.64.8 does. The key was accepted and ignored, so a line with two findings printed one; the default (`true`) is unchanged. The migrate report lists the key as written to the generated config.
- A golangci-lint config with a YAML syntax error, or a value of the wrong type, is documented as exit 3 in every place the docs still said exit 2 (the migrate page and the architecture page). Behaviour was already exit 3, as golangci-lint 2.15.0 exits.
- The architecture page describes parse, type and missing-import errors as `typecheck` findings with exit 1, as the run has done since the run-wide typecheck change.

## pt-br

- Uma configuração do golangci-lint versão 1 lida com `output.uniq-by-line: false` agora reporta cada achado de uma linha, como o golangci-lint 1.64.8 faz. A chave era aceita e ignorada, então uma linha com dois achados imprimia um; o padrão (`true`) não muda. O relatório do `vxlint migrate` lista a chave como escrita na configuração gerada.
- Uma configuração do golangci-lint com erro de sintaxe YAML, ou com um valor do tipo errado, está documentada como saída 3 em todo lugar em que as docs ainda diziam saída 2 (a página do migrate e a da arquitetura). O comportamento já era saída 3, como o golangci-lint 2.15.0 sai.
- A página de arquitetura descreve erros de parse, de tipo e de import ausente como achados `typecheck` com saída 1, como a execução faz desde a mudança do typecheck para a execução inteira.
