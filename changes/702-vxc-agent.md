---
section: Added
---

## en

- `vxc agent install` writes the `vx-setup` skill that matches this binary into `.agents/skills/` (Codex, Copilot, Gemini CLI, Cursor) and `.claude/skills/` (Claude Code), so a coding agent can set up vxc with no checkout of this repository. A rerun replaces only the files it wrote, and `-dry-run` shows the changes first. `vxc agent print` writes the skill to stdout. `vxc agent pick` asks "everything or granular?", shows a checkbox list of the tools, then asks the mode and who drives the onboarding. Agents can pass the same choice as flags. Part of #702.

## pt-br

- `vxc agent install` grava o skill `vx-setup` desta versão do binário em `.agents/skills/` (Codex, Copilot, Gemini CLI, Cursor) e em `.claude/skills/` (Claude Code), para que um agente de código configure o vxc sem clonar este repositório. Rodar de novo substitui só os arquivos que ele mesmo gravou, e `-dry-run` mostra as mudanças antes. `vxc agent print` escreve o skill na saída padrão. `vxc agent pick` pergunta "tudo ou granular?", mostra uma lista de caixas de seleção com as ferramentas e depois pergunta o modo e quem conduz o onboarding. Agentes passam a mesma escolha por flags. Parte de #702.
