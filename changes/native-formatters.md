---
section: Changed
---

## en

- `vxc lint` runs the gofmt and goimports formatters of a golangci-lint config natively through vxfmt instead of handing them to a golangci-lint child: the findings are the ones golangci-lint 2.15.0 reports (`File is not properly formatted`, one per file and formatter, at the line golangci-lint picks), and a config that enables only these formatters starts no child (cobra: wall 0.28 s to 0.03 s, CPU 0.49 s to 0.13 s, largest process 70 MB to 32 MB). The standalone `vxlint` build still delegates them, and a delegated child no longer runs a formatter vxlint ran itself. Fixes a separate change.

## pt-br

- `vxc lint` roda os formatadores gofmt e goimports de uma configuração do golangci-lint nativamente pelo vxfmt, em vez de entregá-los a um processo filho do golangci-lint: os achados são os que o golangci-lint 2.15.0 reporta (`File is not properly formatted`, um por arquivo e formatador, na linha que o golangci-lint escolhe), e uma configuração que habilita só esses formatadores não inicia filho nenhum (cobra: wall de 0,28 s para 0,03 s, CPU de 0,49 s para 0,13 s, maior processo de 70 MB para 32 MB). O build `vxlint` independente ainda os delega, e um filho delegado não roda mais um formatador que o vxlint rodou por conta própria. Corrige a separate change.
