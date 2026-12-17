---
section: Fixed
---

## en

- vxtest stores the result of a test run even when another test created and removed a file in a source folder of its dependencies while it ran. Such a folder was taken as changed, the result was not stored, and the dependent package ran again on the next run, once. A folder counts as changed only when it gains or loses a source file. Fixes #732.

## pt-br

- O vxtest guarda o resultado de um teste mesmo quando outro teste criou e removeu um arquivo em uma pasta de código das dependências dele durante a execução. A pasta era tratada como alterada, o resultado não era guardado e o pacote dependente rodava de novo na execução seguinte, uma vez. Uma pasta só conta como alterada quando ganha ou perde um arquivo de código. Corrige #732.
