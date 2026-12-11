---
section: Changed
---

## en

- vxtest keeps what it learns from parsing each source file (which packages may start processes) in a small per-file cache under the Go build cache directory (`vxtest-anchors/`, one file per source hash and vxtest build, sharded by the first two hex characters), so a run with a fresh `-cache` does not parse unchanged files again. Entries untouched for 30 days and temporary files left by a crash are removed, the directory is capped at 64 MiB and 32768 entries (each entry counts at least one 4 KiB block), an entry that fails its checksum is parsed again, and the trim runs at most once a day. Fixes #260.

## pt-br

- O vxtest guarda o que aprende ao analisar cada arquivo-fonte (quais pacotes podem iniciar processos) num cache pequeno por arquivo, dentro do diretório do cache de build do Go (`vxtest-anchors/`, um arquivo por hash do fonte e build do vxtest, dividido pelos dois primeiros caracteres hex), então uma execução com `-cache` novo não analisa de novo os arquivos que não mudaram. Entradas sem uso há 30 dias e temporários deixados por uma falha são removidos, o diretório tem teto de 64 MiB e 32768 entradas (cada entrada conta pelo menos um bloco de 4 KiB), uma entrada que falha na soma de verificação é analisada de novo e a limpeza roda no máximo uma vez por dia. Corrige #260.
