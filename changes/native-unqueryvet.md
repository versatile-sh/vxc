---
section: Changed
---

## en

- `unqueryvet` runs on vxc's own port (`lint/typed/native/unqueryvet`, from github.com/MirrexOne/unqueryvet v1.5.4, MIT; see NOTICE) instead of the hosted analyzer. The reports, messages and positions are unchanged. The port compiles the allowed-patterns once per run instead of once per query literal, and builds the whitespace pattern once instead of once per query. On prometheus, unqueryvet alone (default settings): user-space instructions 82.0 G to 69.1 G (-15.7%), CPU 21.5 s to 18.3 s (-14.8%), peak RSS 1,305 to 1,238 MiB (-5.1%). `-typed-off native:unqueryvet` runs the hosted analyzer.

## pt-br

- `unqueryvet` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/unqueryvet`, de github.com/MirrexOne/unqueryvet v1.5.4, MIT; veja NOTICE): os relatórios, mensagens e posições são os mesmos. O port compila os padrões de permitidos uma vez por execução em vez de uma vez por literal de consulta, e monta o padrão de espaços em branco uma vez em vez de uma vez por consulta. No prometheus, só o unqueryvet (configurações padrão): instruções do espaço do usuário de 82,0 G para 69,1 G (-15,7%), CPU de 21,5 s para 18,3 s (-14,8%), RSS de pico de 1.305 para 1.238 MiB (-5,1%). `-typed-off native:unqueryvet` roda o analisador hospedado.
