---
section: Fixed
---

## en

- vxfmt's golines no longer differs from golangci-lint 2.15.0 on two shapes it left alone: an `&&` chain in a call argument whose first line is longer than `max-len` is not split further, and a method-chain call led by a long raw string keeps its closing parenthesis on the last argument line instead of gaining a trailing comma and a line for `)`.

## pt-br

- O golines do vxfmt não difere mais do golangci-lint 2.15.0 em dois formatos que ele deixava intactos: uma cadeia de `&&` em um argumento de chamada cuja primeira linha passa de `max-len` não é dividida de novo, e uma chamada em cadeia de métodos iniciada por uma raw string longa mantém o parêntese de fechamento na última linha de argumentos, sem ganhar vírgula final nem uma linha só para o `)`.
