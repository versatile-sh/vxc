---
section: Added
---

## en

- `accept/`: `ACCEPT_VXC_BIN`, a directory with prebuilt vxc, vxlint and vxfmt, and `ACCEPT_VXC_COMMIT`, the commit they were built from, let `vxaccept` run from an extracted `accept/` folder with no vxc checkout: the harness skips the build and the git lookup and records that commit in the tool versions, as for a build. A CI runner that has only release binaries can then run `vxaccept one`. Refs a separate change.

## pt-br

- `accept/`: `ACCEPT_VXC_BIN`, um diretório com o vxc, o vxlint e o vxfmt já compilados, e `ACCEPT_VXC_COMMIT`, o commit de onde vieram, deixam o `vxaccept` rodar a partir de uma pasta `accept/` extraída, sem um checkout do vxc: o harness pula o build e a consulta ao git e registra esse commit nas versões das ferramentas, como num build. Um runner de CI que só tem os binários de uma release pode então rodar `vxaccept one`. Refs a separate change.
