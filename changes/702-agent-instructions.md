---
section: Added
---

## en

- `vxc agent install` also adds a short pointer to the `vx-setup` skill, between `vxc-agent` markers, to the instruction files the repository already has (AGENTS.md, CLAUDE.md, GEMINI.md, .github/copilot-instructions.md, .cursor/rules/vxc.mdc), so an agent that does not scan skill folders still finds it. A rerun replaces only that block; `-create AGENTS.md` adds a missing file, `-instructions=false` writes none. The skill now covers `vxtest -split=auto`, the first run from Go's build cache and patched links. Part of #702.

## pt-br

- `vxc agent install` também acrescenta um ponteiro curto para o skill `vx-setup`, entre marcadores `vxc-agent`, nos arquivos de instruções que o repositório já tem (AGENTS.md, CLAUDE.md, GEMINI.md, .github/copilot-instructions.md, .cursor/rules/vxc.mdc), para que um agente que não lê pastas de skills também o encontre. Rodar de novo substitui só esse bloco; `-create AGENTS.md` cria um arquivo que falta, `-instructions=false` não grava nenhum. O skill agora cobre `vxtest -split=auto`, a primeira execução a partir do cache de build do Go e os links remendados. Parte de #702.
