import type { Lang } from './i18n';
import { docsRoute, siteUrl } from './shared';

export type AgentTool = 'vxlint' | 'vxfmt';
export type AgentScope = AgentTool | 'both';

type Steps = {
  title: Record<AgentScope, string>;
  install: (tools: string, commands: string) => string;
  mise: (commands: string) => string;
  path: string;
  run: Record<AgentTool, string>;
  wire: Record<AgentScope, string>;
  config: string;
  docs: (docs: string, index: string) => string;
  report: string;
};

type Words = { steps: Steps; button: string; copy: string; copied: string; more: string; less: string };

/** The module path each tool installs from, the same ones the getting-started guide shows. */
export const toolModules: Record<AgentTool, string> = {
  vxlint: 'github.com/versatile-sh/vxc/lint/cmd/vxlint',
  vxfmt: 'github.com/versatile-sh/vxc/fmt/cmd/vxfmt',
};

const words: Record<Lang, Words> = {
  en: {
    button: 'Set up with your agent',
    copy: 'Copy the prompt',
    copied: 'Copied: paste it into your agent',
    more: 'Show the whole prompt',
    less: 'Show less',
    steps: {
      title: {
        both: 'Set up vxlint and vxfmt in this repository.',
        vxlint: 'Set up vxlint in this repository.',
        vxfmt: 'Set up vxfmt in this repository.',
      },
      install: (tools, commands) => `Install ${tools} with go install:\n${commands}`,
      mise: (commands) => `If the repository already pins its tools with mise, add them there instead:\n${commands}`,
      path: 'Make sure the Go bin directory is on PATH.',
      run: {
        vxlint: 'Run vxlint in the repository root. Summarise the findings: how many there are, grouped by rule, and which ones look like real bugs. Do not fix anything yet.',
        vxfmt: 'Run vxfmt -l . in the repository root and list the files it would change. Do not write any file yet.',
      },
      wire: {
        both: 'Wire vxlint and vxfmt -l . into the repository pre-commit hook or its CI workflow, whichever it already uses.',
        vxlint: 'Wire vxlint into the repository pre-commit hook or its CI workflow, whichever it already uses.',
        vxfmt: 'Wire vxfmt -l . into the repository pre-commit hook or its CI workflow, whichever it already uses.',
      },
      config: 'If the repository has a golangci-lint configuration, leave it as it is: vxlint reads it as it is.',
      docs: (docs, index) => `Read the docs before you change anything: ${docs}. An index of the docs for agents is at ${index}.`,
      report: 'When you finish, report what you installed, the summary of the findings and every file you changed.',
    },
  },
  'pt-br': {
    button: 'Configurar com o seu agente',
    copy: 'Copiar o prompt',
    copied: 'Copiado: cole no seu agente',
    more: 'Mostrar o prompt inteiro',
    less: 'Mostrar menos',
    steps: {
      title: {
        both: 'Configure o vxlint e o vxfmt neste repositório.',
        vxlint: 'Configure o vxlint neste repositório.',
        vxfmt: 'Configure o vxfmt neste repositório.',
      },
      install: (tools, commands) => `Instale ${tools} com go install:\n${commands}`,
      mise: (commands) => `Se o repositório já fixa as suas ferramentas com o mise, adicione-as lá em vez disso:\n${commands}`,
      path: 'Confira que o diretório bin do Go está no PATH.',
      run: {
        vxlint: 'Rode o vxlint na raiz do repositório. Resuma os achados: quantos são, agrupados por regra, e quais parecem bugs de verdade. Ainda não corrija nada.',
        vxfmt: 'Rode vxfmt -l . na raiz do repositório e liste os arquivos que ele mudaria. Ainda não escreva nenhum arquivo.',
      },
      wire: {
        both: 'Ligue o vxlint e o vxfmt -l . ao pre-commit do repositório ou ao seu workflow de CI, o que ele já usar.',
        vxlint: 'Ligue o vxlint ao pre-commit do repositório ou ao seu workflow de CI, o que ele já usar.',
        vxfmt: 'Ligue o vxfmt -l . ao pre-commit do repositório ou ao seu workflow de CI, o que ele já usar.',
      },
      config: 'Se o repositório tem uma configuração do golangci-lint, deixe-a como está: o vxlint a lê como está.',
      docs: (docs, index) => `Leia a documentação antes de mudar qualquer coisa: ${docs}. Um índice da documentação para agentes está em ${index}.`,
      report: 'Ao terminar, relate o que você instalou, o resumo dos achados e cada arquivo que você mudou.',
    },
  },
};

const toolsOf = (scope: AgentScope): AgentTool[] => (scope === 'both' ? ['vxlint', 'vxfmt'] : [scope]);

/** The ready-to-paste prompt for a coding agent, in plain words: install, run, wire in, read the docs; scoped to one tool or both. */
export function agentPrompt(lang: Lang, scope: AgentScope = 'both'): string {
  const { steps } = words[lang];
  const tools = toolsOf(scope);
  const goInstall = tools.map((tool) => `go install ${toolModules[tool]}@latest`).join('\n');
  const miseInstall = tools.map((tool) => `mise use go:${toolModules[tool]}@latest`).join('\n');
  const run = tools.map((tool) => steps.run[tool]).join(' ');
  const config = tools.includes('vxlint') ? ` ${steps.config}` : '';
  const items = [
    `${steps.install(new Intl.ListFormat(lang === 'en' ? 'en' : 'pt-BR', { type: 'conjunction' }).format(tools), goInstall)}\n${steps.mise(miseInstall)}\n${steps.path}`,
    run,
    `${steps.wire[scope]}${config}`,
    steps.docs(`${siteUrl}${docsRoute}`, `${siteUrl}/llms.txt`),
  ];
  return [steps.title[scope], '', ...items.map((item, index) => `${index + 1}. ${item}`), '', steps.report].join('\n');
}

/** The words of the prompt's controls: the label of the quiet link, the copy action of the install box, the announcement after a copy, and the toggle that shows the prompt whole or short. */
export function agentPromptWords(lang: Lang): { button: string; copy: string; copied: string; more: string; less: string } {
  const { button, copy, copied, more, less } = words[lang];
  return { button, copy, copied, more, less };
}

const SCOPES: Record<string, AgentScope> = {
  'guide/linter/index': 'vxlint',
  'guide/formatter/index': 'vxfmt',
  'guide/getting-started': 'both',
};

/** The scope of the prompt a docs page carries, from its content path in either language; null for a page with none. */
export function agentScopeOf(path: string): AgentScope | null {
  return SCOPES[path.replace(/\.pt-br(?=\.mdx?$)/, '').replace(/\.mdx?$/, '')] ?? null;
}
