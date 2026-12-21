---
section: Fixed
---

## en

- vxlint reports a `//go:embed` directive the compiler rejects again, such as one on a variable of the wrong type, inside a function or without `import "embed"`. v0.6.1 reported only the ones `go list` rejects. A repeated run also no longer lists the packages when the source proves every directive, in a module without a workspace or a vendor directory. Closes #839.

## pt-br

- O vxlint volta a reportar uma diretiva `//go:embed` que o compilador rejeita, como a de uma variável do tipo errado, dentro de uma função ou sem `import "embed"`. A v0.6.1 só reportava as que o `go list` rejeita. Uma execução repetida também não lista mais os pacotes quando o código-fonte prova todas as diretivas, num módulo sem workspace nem pasta vendor. Fecha #839.
