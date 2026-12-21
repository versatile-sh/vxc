---
section: Fixed
---

## en

- vxlint reports a `//go:embed` directive the compiler rejects again, such as one on a variable of the wrong type, inside a function or without `import "embed"`. v0.6.1 reported only a pattern that matches no file. A valid directive is now proven from the source, so a repeated run without changes no longer lists the packages. Fixes #839.

## pt-br

- O vxlint volta a reportar uma diretiva `//go:embed` que o compilador rejeita, como a de uma variável do tipo errado, dentro de uma função ou sem `import "embed"`. A v0.6.1 só reportava o padrão que não casa com nenhum arquivo. Uma diretiva válida agora é provada pelo código-fonte, então uma execução repetida sem mudanças não lista mais os pacotes. Corrige #839.
