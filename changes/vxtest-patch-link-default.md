---
section: Changed
---

## en

- vxtest patches the test binary of an edited package instead of linking it again by default, on linux/amd64 with `-build scheduled`. `VXTEST_PATCH_LINK=off` turns it off; a path in `VXTEST_PATCH_LINK` still names the linker to use. The binary is the one a full link makes, and Go's own linker does the work wherever the patch cannot.

## pt-br

- O vxtest agora faz por padrão o binário de teste de um pacote editado a partir do anterior, em vez de linkar de novo, em linux/amd64 com `-build scheduled`. `VXTEST_PATCH_LINK=off` desliga; um caminho em `VXTEST_PATCH_LINK` ainda indica o linker a usar. O binário é o que um link completo faz, e o linker do próprio Go faz o trabalho onde o remendo não alcança.
