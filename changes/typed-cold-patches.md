---
section: Changed
---

## en

- Typed cold path: six patches to the vendored staticcheck remove the IR work that stayed reachable or repeated: removed debug references are dropped, the expression-to-value table is sorted, lifting and liftability avoid per-store and quadratic passes, and callcheck prefilters names. On prometheus cold, instructions fall about 2.8% and allocation about 2.2% in bytes and 2.8% in objects, with identical output.

## pt-br

- Caminho frio tipado: seis patches no staticcheck vendorizado removem trabalho de IR que ficava alcançável ou se repetia: referências de depuração removidas são descartadas, a tabela de expressão para valor fica ordenada, a elevação e a liberdade de elevação evitam passes por store e quadráticos, e o callcheck pré-filtra nomes. No prometheus frio, as instruções caem cerca de 2,8% e a alocação cerca de 2,2% em bytes e 2,8% em objetos, com saída idêntica.
