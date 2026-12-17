---
section: Added
---

## en

- `VXTEST_SHARE_LINK=auto` makes a run with many test binaries link them with one process that reads every package once, on linux/amd64 with `-build scheduled`. It is off by default. vxtest builds that linker from the sources of your own toolchain at the start of a run with 40 or more test binaries, and uses it from the moment it is there. The binaries are the ones of Go's own linker, which also does every link that the shared one does not finish or does not cover. `VXTEST_SHARE_LINK_CHECK=1` links everything twice and compares, `VXTEST_SHARE_LINK_LOG=1` says who made each link.

## pt-br

- `VXTEST_SHARE_LINK=auto` faz uma rodada com muitos binários de teste linkar todos com um processo que lê cada pacote uma vez só, em linux/amd64 com `-build scheduled`. Vem desligado. O vxtest monta esse linker a partir do código do seu próprio toolchain no começo de uma rodada com 40 ou mais binários de teste, e o usa assim que ele existe. Os binários são os mesmos do linker do próprio Go, que também faz todo link que o compartilhado não termina ou não cobre. `VXTEST_SHARE_LINK_CHECK=1` linka tudo duas vezes e compara, `VXTEST_SHARE_LINK_LOG=1` diz quem fez cada link.
