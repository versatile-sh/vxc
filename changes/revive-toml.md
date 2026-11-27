---
section: Changed
---

## en

- `vxlint` reads a revive configuration file (`revive.toml`, `.revive.toml`) as revive 1.17.1 reads it with `-config`, and runs the hosted revive with its rules, arguments, severity, exclusions, directives and confidence. Its default lookup is revive's own: `$XDG_CONFIG_HOME/revive.toml`, else `$HOME/revive.toml` (with `XDG_CONFIG_HOME` unset, revive's join reads `revive.toml` in the working directory, and vxlint does the same). A `revive.toml` in the folder is no longer mapped to `doc-comment`. The hosted revive gets file names relative to the working directory, so `exclude` globs match as revive matches them. Proven by 140 revive scenarios against `revive -config` (equal on every scenario).

## pt-br

- O `vxlint` lê um arquivo de configuração do revive (`revive.toml`, `.revive.toml`) como o revive 1.17.1 o lê com `-config`, e roda o revive hospedado com suas regras, argumentos, severidade, exclusões, diretivas e confiança. A busca padrão é a do próprio revive: `$XDG_CONFIG_HOME/revive.toml`, senão `$HOME/revive.toml` (com `XDG_CONFIG_HOME` não definido, a junção do revive lê `revive.toml` no diretório de trabalho, e o vxlint faz o mesmo). Um `revive.toml` na pasta não é mais mapeado para `doc-comment`. O revive hospedado recebe nomes de arquivo relativos ao diretório de trabalho, então os globs de `exclude` casam como no revive. Provado por 140 cenários do revive contra `revive -config` (iguais em todos).
