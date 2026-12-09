---
section: Added
---

## en

- `musttag` runs on vxc's own implementation (`lint/typed/native/musttag`) instead of a nested `golangci-lint run`. It is a clean-room implementation, written from musttag's public documentation and from black-box runs of golangci-lint 2.15.0, because upstream is MPL-2.0. It checks the built-in encoding/json, encoding/xml, gopkg.in/yaml.v3, BurntSushi/toml, mitchellh/mapstructure and jmoiron/sqlx functions and reads the `functions` setting: an entry adds a function or replaces a built-in one, and an `arg-pos` past the arguments of a call fails the run as golangci-lint does (exit 3, worded differently on stderr).

## pt-br

- `musttag` roda na implementação própria do vxc (`lint/typed/native/musttag`) em vez de um `golangci-lint run` aninhado. É uma implementação em sala limpa, escrita a partir da documentação pública do musttag e de execuções caixa-preta do golangci-lint 2.15.0, porque o upstream é MPL-2.0. Ele checa as funções embutidas de encoding/json, encoding/xml, gopkg.in/yaml.v3, BurntSushi/toml, mitchellh/mapstructure e jmoiron/sqlx e lê a configuração `functions`: uma entrada adiciona uma função ou substitui uma embutida, e um `arg-pos` além dos argumentos de uma chamada faz a execução falhar como no golangci-lint (saída 3, com outro texto no stderr).
