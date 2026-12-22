---
section: Fixed
---

## en

- vxlint reports a `//go:embed` directive the compiler rejects again, such as one on a variable of the wrong type, inside a function or without `import "embed"`. v0.6.1 reported only the ones `go list` rejects. Only a package whose directive the source does not prove is compiled. Closes #839.

## pt-br

- O vxlint volta a reportar uma diretiva `//go:embed` que o compilador rejeita, como a de uma variável do tipo errado, dentro de uma função ou sem `import "embed"`. A v0.6.1 só reportava as que o `go list` rejeita. Só é compilado o pacote que tem uma diretiva que o código-fonte não prova. Fecha #839.
