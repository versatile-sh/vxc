---
section: Changed
---

## en

- A package under the module's or workspace's `vendor/` folder is now kept in the typed dependency tier, like a module-cache package, keyed by the content of its files: a hand edit inside `vendor/` still misses the cache. Cleaning the results with `vxlint cache clean -results` no longer checks every vendored package again. `-typed-off vendor-deps` keeps the old placement; findings are unchanged (#360).

## pt-br

- Um pacote sob a pasta `vendor/` do módulo ou do workspace agora fica na camada de dependências do analisador tipado, como um pacote do cache de módulos, com chave pelo conteúdo dos arquivos: uma edição manual dentro de `vendor/` continua errando o cache. Limpar os resultados com `vxlint cache clean -results` não verifica mais todos os pacotes vendorizados de novo. `-typed-off vendor-deps` mantém a colocação antiga; os achados não mudam (#360).
