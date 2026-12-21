---
section: Changed
---

## en

- vxlint no longer checks every dependent package again after an edit an importer cannot see, such as a new private function, unless an enabled linter records that edit for the importers (`contextcheck` does). An edit to a dependency that `bodyclose`, `exhaustruct_v5`, `wrapcheck`, `structtag` or `gochecksumtype` reads in its source, such as a `//bodyclose:handled` comment, now reaches the importers, which kept the earlier result. The first run after the upgrade fills the cache again. Closes #840.

## pt-br

- O vxlint não confere mais de novo todos os pacotes dependentes depois de uma edição que quem importa não enxerga, como uma função privada nova, a menos que um linter ligado registre essa edição para quem importa (o `contextcheck` registra). Uma edição numa dependência que `bodyclose`, `exhaustruct_v5`, `wrapcheck`, `structtag` ou `gochecksumtype` lê no código-fonte dela, como um comentário `//bodyclose:handled`, agora chega a quem importa, que antes mantinha o resultado anterior. A primeira execução depois da atualização preenche o cache de novo. Fecha #840.
