---
section: Added
---

## en

- Licence gate: `mise run licence` lists every module linked into vxc, vxc-typed, vxlint, vxfmt and vxtest and fails on any licence other than MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, Unlicense or 0BSD (reviewed exceptions live in `tools/licence-exceptions.json`, none today), on a linked module's `NOTICE` file missing from ours, and on a copied-code folder with a licence file that `NOTICE` does not name. `NOTICE` now names the twelve vendored analyzers, three native ports and the gcsizes copy it missed, and reproduces the `NOTICE` files of the Prometheus, protobuf-extensions and yaml dependencies as Apache-2.0 requires. The documentation site serves `/third-party-licences.txt` with the licence texts of its npm packages and fonts. Closes a separate change.

## pt-br

- Gate de licenças: `mise run licence` lista cada módulo ligado em vxc, vxc-typed, vxlint, vxfmt e vxtest e falha em qualquer licença fora de MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, Unlicense ou 0BSD (exceções revisadas ficam em `tools/licence-exceptions.json`, nenhuma hoje), em arquivo `NOTICE` de módulo ligado ausente do nosso e em pasta de código copiado com arquivo de licença que o `NOTICE` não cita. O `NOTICE` agora cita os doze analisadores vendorizados, três portes nativos e a cópia de gcsizes que faltavam, e reproduz os `NOTICE` das dependências Prometheus, protobuf-extensions e yaml como a Apache-2.0 exige. O site de documentação serve `/third-party-licences.txt` com os textos de licença dos pacotes npm e das fontes. Closes a separate change.
