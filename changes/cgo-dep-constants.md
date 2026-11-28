---
section: Fixed
---

## en

- Constants that a cgo dependency defines from C symbols (for example `libvirt.DOMAIN_XML_SECURE`) keep their type, so passing one no longer produces a false `typecheck` finding that hid every other finding of the run. Refs a separate change.

## pt-br

- As constantes que uma dependência cgo define a partir de símbolos C (por exemplo `libvirt.DOMAIN_XML_SECURE`) mantêm o tipo, e passá-las deixa de gerar um achado `typecheck` falso que escondia todos os outros achados da execução. Refs a separate change.
