---
section: Fixed
---

## en

- The remote cache no longer lets any client write what every runner reads. `vxlint cache-server` requires the bearer token in `VXC_CACHE_TOKEN` on every GET and PUT when it is set (scheme in any case; 401 otherwise), and refuses to listen on a non-loopback address without a token unless `-insecure` is given; `-remote-cache` clients send the same variable, and warn once when they would send it over plain http to a host that is not loopback. `-remote-cache-readonly` (or `VXC_CACHE_READONLY=1`) reads the remote and never writes it, so pull-request runs read and only trusted main-branch runs write. The S3 backend signs `AWS_SESSION_TOKEN`, so temporary credentials such as those of CI OIDC work. The docs describe the threat model and the recommended setup. Fixes a separate change.

## pt-br

- O cache remoto não deixa mais qualquer cliente gravar o que todos os runners leem. O `vxlint cache-server` exige o token bearer de `VXC_CACHE_TOKEN` em todo GET e PUT quando ele está definido (esquema em qualquer caixa; 401 caso contrário), e se recusa a escutar em um endereço que não é de loopback sem token, a menos que `-insecure` seja passado; os clientes de `-remote-cache` enviam a mesma variável, e avisam uma vez quando a enviariam por http simples a um host que não é de loopback. `-remote-cache-readonly` (ou `VXC_CACHE_READONLY=1`) lê o remoto e nunca grava nele, então execuções de pull request leem e só execuções confiáveis da branch principal gravam. O backend S3 assina `AWS_SESSION_TOKEN`, então credenciais temporárias, como as do OIDC do CI, funcionam. A documentação descreve o modelo de ameaça e a configuração recomendada. Fixes a separate change.
