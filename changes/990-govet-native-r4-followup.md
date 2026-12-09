---
section: Changed
---

## en

- The typed engine fails a package whose non-Go files it cannot list (an unreadable directory, two packages in one directory), as go list does, instead of passing no `Pass.OtherFiles`; a directory with no Go file is still fine. A non-Go or build-excluded file that cannot be read when the typed cache key is computed now changes the key instead of counting as an empty file.

## pt-br

- O motor tipado falha um pacote cujos arquivos que não são Go ele não consegue listar (um diretório ilegível, dois pacotes num diretório), como o go list faz, em vez de não passar nenhum `Pass.OtherFiles`; um diretório sem arquivo Go continua aceito. Um arquivo que não é Go, ou excluído do build, que não pode ser lido quando a chave do cache tipado é calculada agora muda a chave em vez de contar como um arquivo vazio.
