---
section: Changed
---

## en

- The typed daemon returns freed heap to the operating system once about one second passes with no request, so an idle daemon no longer keeps its last request's peak memory until its idle timeout. A new request cancels the release, and it never runs during a request. Fixes #8.

## pt-br

- O daemon tipado devolve ao sistema operacional a memória livre do heap quando passa cerca de um segundo sem requisição, então um daemon ocioso não mantém o pico da última requisição até o tempo limite de inatividade. Uma nova requisição cancela a liberação, e ela nunca roda durante uma requisição. Fixes #8.
