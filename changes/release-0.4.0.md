---
section: Added
---

## en

- vxc is a suite of Go tools in one binary, `vxc`, with `vxc lint`, `vxc fmt` and `vxc migrate`. The linter and the formatter also ship as their own binaries, vxlint and vxfmt. This is the first release with download archives for the GitHub Action.
- `vxc lint` reads a `.golangci.yml` as it is and reports what golangci-lint 2.15.0 reports. It runs syntax rules per file as soon as each file is parsed, with no package loading. With `-typed` it also runs analyzers on type-checked packages, one package at a time, with a cache per package. That covers every go vet pass of golangci-lint's `govet`, the 160 checks of staticcheck, and the golangci-lint linters under their own names: of 115 linters, 57 run on vxc's own code, 57 run the upstream analyzer unmodified and 1 is partial. When a config enables a linter vxc lacks, vxc runs golangci-lint for it and merges its findings. Output is `text`, `json`, `sarif` or `github`; `-new-from-rev` and the other new-code filters, `//nolint`, exclusions and the issue caps work as in golangci-lint. A daemon and a shared remote cache (HTTP or S3) keep the typed cache warm across runs.
- `vxc fmt` runs gofmt (`-s`, `-r`), gofumpt, goimports, gci and golines in one pass over each file, byte-identical to each tool run in golangci-lint's order, with a cache; `-l`, `-w`, `-d`, `-check` and standard input.
- `vxc migrate` writes one `vxc.yml` from a `.golangci.yml`, `.vxlint.yml` or `.vxfmt.yml`, and reports what it carries in full, in part or not at all.
- The modules `lint`, `kit`, `fmt` and `parser` retract v0.2.0 and v0.3.0: tags of an earlier history of this repository, published before v0.1.0, which `go install …@latest` picked. That is also why the version goes from 0.1.0 to 0.4.0.
- Install with `go install vxc.versatile.sh/cmd/vxc@v0.4.0 vxc.versatile.sh/cmd/vxc/vxc-typed@v0.4.0` (Go 1.27.3 or later).
- Not in this release: a fixer, a language server for `vxc lint` (vxfmt has one) and the `swaggo` formatter.

## pt-br

- O vxc é um conjunto de ferramentas de Go num binário, `vxc`, com `vxc lint`, `vxc fmt` e `vxc migrate`. O linter e o formatador também saem como binários próprios, vxlint e vxfmt. Este é o primeiro lançamento com arquivos para download para a GitHub Action.
- O `vxc lint` lê um `.golangci.yml` como está e reporta o que o golangci-lint 2.15.0 reporta. Ele roda regras de sintaxe por arquivo assim que cada arquivo é lido, sem carregar pacotes. Com `-typed` roda também analisadores sobre pacotes com tipos verificados, um pacote por vez, com cache por pacote. Isso cobre todas as passagens do go vet do `govet` do golangci-lint, os 160 checks do staticcheck e os linters do golangci-lint com os próprios nomes: de 115 linters, 57 rodam em código do próprio vxc, 57 rodam o analisador original sem alteração e 1 é parcial. Quando a configuração liga um linter que o vxc não tem, o vxc roda o golangci-lint para ele e junta os achados. A saída é `text`, `json`, `sarif` ou `github`; o `-new-from-rev` e os outros filtros de código novo, o `//nolint`, as exclusões e os limites de achados funcionam como no golangci-lint. Um daemon e um cache remoto compartilhado (HTTP ou S3) mantêm o cache de tipos aquecido entre execuções.
- O `vxc fmt` roda gofmt (`-s`, `-r`), gofumpt, goimports, gci e golines numa passada por arquivo, com saída idêntica byte a byte à de cada ferramenta na ordem do golangci-lint, com cache; `-l`, `-w`, `-d`, `-check` e entrada padrão.
- O `vxc migrate` escreve um único `vxc.yml` a partir de um `.golangci.yml`, `.vxlint.yml` ou `.vxfmt.yml`, e diz o que leva por completo, em parte ou não leva.
- Os módulos `lint`, `kit`, `fmt` e `parser` retiram (`retract`) a v0.2.0 e a v0.3.0: tags de uma história anterior deste repositório, publicadas antes da v0.1.0, que o `go install …@latest` escolhia. É também por isso que a versão vai de 0.1.0 para 0.4.0.
- Instale com `go install vxc.versatile.sh/cmd/vxc@v0.4.0 vxc.versatile.sh/cmd/vxc/vxc-typed@v0.4.0` (Go 1.27.3 ou mais novo).
- Fora deste lançamento: um corretor automático, um servidor de linguagem para o `vxc lint` (o vxfmt tem um) e o formatador `swaggo`.
