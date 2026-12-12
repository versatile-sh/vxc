---
section: Fixed
---

## en

- `vxtest -build native` no longer embeds the path of the Go build cache in a test binary: it compiles the test main itself, with its path trimmed, instead of linking the one `go list` compiled from a file inside `GOCACHE`. The same tree with the cache restored at another path, or shared through the remote cache, now links the same binary and replays by content. The compile costs about 35 ms per package, once: it is kept in the object cache.

## pt-br

- `vxtest -build native` não embute mais o caminho do cache de build do Go no binário de teste: ele compila o test main por conta própria, com o caminho aparado, em vez de linkar o que o `go list` compilou a partir de um arquivo dentro do `GOCACHE`. A mesma árvore com o cache restaurado em outro caminho, ou compartilhado pelo cache remoto, agora linka o mesmo binário e faz replay por conteúdo. A compilação custa cerca de 35 ms por pacote, uma vez: ela fica no cache de objetos.
