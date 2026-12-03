---
section: Fixed
---

## en

- The typed daemon's socket falls back to a shorter path when the temp directory is long: the fallback had no length check, so a long TMPDIR gave a socket path over the 108-byte unix limit, the daemon was skipped with a warning and every request ran in-process. The fallback now ends in a fixed short root.

## pt-br

- O socket do daemon tipado agora cai para um caminho mais curto quando o diretório temporário é longo: o fallback não tinha checagem de tamanho, então um TMPDIR longo dava um caminho de socket acima do limite unix de 108 bytes, o daemon era pulado com um aviso e toda requisição rodava no próprio processo. O fallback agora termina em uma raiz fixa e curta.
