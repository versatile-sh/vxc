---
section: Added
---

## en

- A GitHub Action, `uses: versatile-sh/vxc@vX.Y.Z`: it downloads the release archive for the runner (Linux or macOS, amd64 or arm64), checks it against the release's `SHA256SUMS`, and runs `vxc lint -format github`, so findings show as annotations. Inputs: `version` (default: the version of the action's tag), `working-directory`, `args` (default `-full-parse`), `only-new-issues` (the pull request's patch through `-new-from-patch`, the pushed range through `-new-from-rev`) and `cache` (the vxc cache kept with `actions/cache`, saved also when the lint step fails). `tools/release-archives.sh X.Y.Z <dir>` builds the archives and the `SHA256SUMS` it installs (#1182).

## pt-br

- Uma GitHub Action, `uses: versatile-sh/vxc@vX.Y.Z`: ela baixa o arquivo da versão para o runner (Linux ou macOS, amd64 ou arm64), confere com o `SHA256SUMS` da versão e roda `vxc lint -format github`, para que os achados apareçam como anotações. Entradas: `version` (padrão: a versão da tag da action), `working-directory`, `args` (padrão `-full-parse`), `only-new-issues` (o patch do pull request por `-new-from-patch`, o intervalo enviado no push por `-new-from-rev`) e `cache` (o cache do vxc guardado com `actions/cache`, salvo também quando o lint falha). `tools/release-archives.sh X.Y.Z <dir>` gera os arquivos e o `SHA256SUMS` que ela instala (#1182).
