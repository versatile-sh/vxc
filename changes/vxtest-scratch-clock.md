---
section: Fixed
---

## en

- The result of a test that read a directory where another test of the same run had a temporary file is stored again every time. The file system stamps files by a clock that is up to a few milliseconds late, so a file made right after the run began could look older than the run, and the test then ran again the next time although nothing had changed.

## pt-br

- O resultado de um teste que leu um diretório onde outro teste da mesma rodada tinha um arquivo temporário volta a ser sempre guardado. O sistema de arquivos marca a hora com um relógio que atrasa até alguns milissegundos; por isso um arquivo criado logo depois do início da rodada podia parecer mais velho que ela, e o teste rodava de novo na vez seguinte sem que nada tivesse mudado.
