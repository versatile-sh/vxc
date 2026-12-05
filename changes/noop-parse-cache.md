---
section: Changed
---

## en

- A vxlint run over a tree that did not change is faster: the typecheck pass no longer parses every Go file twice on each run. It remembers each file's syntax errors, and whether the file needs the compiler, by the file's content, so only an edited file is parsed again. On go-ethereum a no-edit run takes 39% fewer instructions and 31% less CPU. The cache's stat index now also keys the device, takes the stat from the open file it reads, and never trusts a stat on FUSE (SSHFS among them), SquashFS, EROFS or ISO 9660, where an in-place edit can keep the size and both times. Refs a separate change.

## pt-br

- Uma execução do vxlint sobre uma árvore que não mudou fica mais rápida: a passagem de typecheck não faz mais o parse de cada arquivo Go duas vezes a cada execução. Ela lembra os erros de sintaxe de cada arquivo, e se o arquivo precisa do compilador, pelo conteúdo do arquivo, então só um arquivo editado passa pelo parse de novo. No go-ethereum, uma execução sem edição faz 39% menos instruções e usa 31% menos CPU. O índice de stat do cache agora também usa o dispositivo, tira o stat do arquivo aberto que lê e nunca confia num stat em FUSE (entre eles o SSHFS), SquashFS, EROFS ou ISO 9660, onde uma edição no lugar pode manter o tamanho e as duas datas. Refs a separate change.
