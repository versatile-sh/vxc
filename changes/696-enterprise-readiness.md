---
section: Added
---

## en

- Releases are now built on a GitHub-hosted runner with signed build provenance, SPDX and CycloneDX SBOMs, and a `THIRD_PARTY_LICENSES` file in every archive. `SECURITY.md` explains how to verify them with `gh attestation verify`, also offline with the provenance bundle published with each release.
- New documents: a trust page (`docs/trust.md`) that links every claim to its proof, a threat model that lists what each tool reads, writes, runs and sends over the network, a governance page, a support policy, a draft trademark policy and an OpenSSF Security Insights file. Releases are built with Go 1.27.5.
- A new check fails when a package the binaries link starts importing a network package without a stated reason, so "no telemetry" is verified on every change.

## pt-br

- Os releases agora são construídos num runner hospedado do GitHub, com proveniência de build assinada, SBOMs SPDX e CycloneDX e um arquivo `THIRD_PARTY_LICENSES` em cada pacote. O `SECURITY.md` explica como verificá-los com `gh attestation verify`, inclusive offline, com o pacote de proveniência publicado em cada release.
- Novos documentos: uma página de confiança (`docs/trust.md`) que liga cada afirmação à sua prova, um modelo de ameaças que lista o que cada ferramenta lê, grava, executa e envia pela rede, uma página de governança, uma política de suporte, um rascunho de política de marca e um arquivo OpenSSF Security Insights. Os releases usam Go 1.27.5.
- Uma nova verificação falha quando um pacote ligado aos binários passa a importar um pacote de rede sem motivo declarado, então "sem telemetria" é verificado a cada mudança.
