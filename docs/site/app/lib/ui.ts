import type { Lang } from './i18n';
import type { Status } from './source';

type Tool = { id: string; name: string; what: string; status: Status; href: string };

type Strings = {
  nav: { guide: string; tools: string; learn: string; contribute: string; benchmarks: string };
  sidebar: { introduction: string; configure: string; features: string; migration: string; reference: string; resources: string; contribute: string; overview: string; rules: string; results: string };
  status: Record<Status, string>;
  tools: Tool[];
  meta: { title: string; description: string };
  hero: { lines: [string, string]; lead: string; note: string; start: string; numbers: string; by: string; copy: string; copied: string };
  race: { lines: [string, string]; lead: string; report: string; method: string };
  grid: { lines: [string, string]; lead: string };
  how: { lines: [string, string]; steps: { title: string; text: string }[]; output: string };
  faq: { lines: [string, string]; items: { q: string; a: string }[] };
  close: { lines: [string, string]; lead: string; start: string; discord: string };
  footer: { docs: string; tools: string; project: string; by: string; changelog: string; license: string; security: string };
  notFound: { title: string; back: string };
};

const en: Strings = {
  nav: { guide: 'Guide', tools: 'Tools', learn: 'Learn', contribute: 'Contribute', benchmarks: 'Benchmarks' },
  sidebar: { introduction: 'Introduction', configure: 'Configure and integrate', features: 'Features', migration: 'Migration', reference: 'Reference', resources: 'Resources', contribute: 'Contribute', overview: 'Overview', rules: 'Rules', results: 'All benchmark results' },
  status: {
    available: 'Available',
    developer: 'Developer tool',
    internal: 'Inside vxlint',
    planned: 'Planned',
    research: 'In research',
    'coming-soon': 'Coming soon',
  },
  tools: [
    { id: 'vxlint', name: 'vxlint', what: 'Linter: syntax rules per file, in parallel', status: 'available', href: '/docs/guide/linter' },
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatter: gofmt, gofumpt, goimports and gci in one pass, byte-identical', status: 'available', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Runs go test on only the packages a change can affect', status: 'available', href: '/docs/guide/test-runner' },
  ],
  meta: {
    title: 'vxc: high-performance Go tools',
    description:
      'High-performance Go tools: lint, format and test in milliseconds. vxlint runs syntax rules per file with no package loading, 14x to 28x faster than golangci-lint on the same work.',
  },
  hero: {
    lines: ['High-performance Go tools.', 'Lint in milliseconds.'],
    lead: 'vxc is a suite of Go tools, each its own binary. vxlint runs syntax rules on each file as soon as it is parsed, with no package loading and no type checking; vxfmt formats like gofmt, gofumpt, goimports and gci in one pass.',
    note: 'Requires Go 1.27 or later.',
    start: 'Get started',
    numbers: 'See the benchmarks',
    by: 'by versatile.sh',
    copy: 'Copy the command',
    copied: 'Copied',
  },
  race: {
    lines: ['Same work, same findings.', 'A fraction of the time.'],
    lead: 'Every row is a measured run on a public Go project at a pinned commit, four physical cores, median of the runs. A speedup is claimed only where both tools reported the same findings; the other rows are context.',
    report: 'All vxlint benchmarks',
    method: 'How it is measured',
  },
  grid: {
    lines: ['One toolchain,', 'built one tool at a time.'],
    lead: 'Every part of vxc carries its status. Only vxlint and vxbench run today; the rest is the plan, stated as a plan.',
  },
  how: {
    lines: ['Parse once.', 'Run every rule.'],
    steps: [
      { title: 'Walk', text: 'Lists the files go list ./... would see, stops at nested modules and skips testdata, vendor and hidden folders.' },
      { title: 'Parse', text: 'One worker per core loads each file under the build constraints of the platform and parses it once.' },
      { title: 'Check', text: 'Every syntax rule runs on that tree. A rule never sees types, so nothing is compiled.' },
      { title: 'Report', text: 'Findings are sorted by file, line and column, so the output is the same on every run.' },
    ],
    output: 'On cobra, 576 findings and a summary on standard error:',
  },
  faq: {
    lines: ['Questions,', 'answered plainly.'],
    items: [
      {
        q: 'Does vxlint replace golangci-lint?',
        a: 'No. vxlint ships eight syntax rules and nolint-unused. Typed rules, a fixer and editor integration are not in this release, so golangci-lint still runs the typed checks.',
      },
      {
        q: 'Which rules does it run?',
        a: 'doc-comment, adr-ref, clock-seam, env-root and layout; no-init, forbid-call and deny-import, the syntax-only linters gochecknoinits, forbidigo and depguard; and nolint-unused, off by default.',
      },
      {
        q: 'Why is it so much faster?',
        a: 'A syntax rule needs one parsed file, not loaded packages. vxlint never type-checks, so it never compiles a dependency, and it skips function bodies no rule reads.',
      },
      {
        q: 'How do I run it in CI?',
        a: 'Run vxlint -full-parse, so a syntax error inside a function body is reported, and pick -format github for annotations or -format sarif for code scanning. Exit 1 means error findings; exit 2 means a failure.',
      },
    ],
  },
  close: {
    lines: ['Lint before you commit.', 'It is already done.'],
    lead: 'Install vxlint, run it on a module, and read the findings in the time it takes to look at the terminal.',
    start: 'Read the quickstart',
    discord: 'Join the Discord',
  },
  footer: {
    docs: 'Docs',
    tools: 'Tools',
    project: 'Project',
    by: 'vxc is built by versatile.sh.',
    changelog: 'Releases',
    license: 'MIT licence',
    security: 'Security',
  },
  notFound: { title: 'Page not found', back: 'Back to the docs' },
};

const ptBr: Strings = {
  nav: { guide: 'Guia', tools: 'Ferramentas', learn: 'Aprender', contribute: 'Contribuir', benchmarks: 'Benchmarks' },
  sidebar: { introduction: 'Introdução', configure: 'Configurar e integrar', features: 'Funcionalidades', migration: 'Migração', reference: 'Referência', resources: 'Recursos', contribute: 'Contribuir', overview: 'Visão geral', rules: 'Regras', results: 'Todos os resultados' },
  status: {
    available: 'Disponível',
    developer: 'Ferramenta de desenvolvimento',
    internal: 'Dentro do vxlint',
    planned: 'Planejado',
    research: 'Em pesquisa',
    'coming-soon': 'Em breve',
  },
  tools: [
    { id: 'vxlint', name: 'vxlint', what: 'Linter: regras de sintaxe por arquivo, em paralelo', status: 'available', href: '/docs/guide/linter' },
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatador: gofmt, gofumpt, goimports e gci em uma passada, idêntico byte a byte', status: 'available', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Roda go test só nos pacotes que uma mudança pode afetar', status: 'available', href: '/docs/guide/test-runner' },
  ],
  meta: {
    title: 'vxc: ferramentas Go de alto desempenho',
    description:
      'Ferramentas Go de alto desempenho: lint, formatação e testes em milissegundos. O vxlint roda regras de sintaxe por arquivo sem carregar pacotes, de 14x a 28x mais rápido que o golangci-lint no mesmo trabalho.',
  },
  hero: {
    lines: ['Ferramentas Go de alto desempenho.', 'Lint em milissegundos.'],
    lead: 'O vxc é uma suíte de ferramentas Go, cada uma com seu binário. O vxlint roda regras de sintaxe em cada arquivo assim que o arquivo é lido, sem carregar pacotes e sem checar tipos; o vxfmt formata como gofmt, gofumpt, goimports e gci em uma passada.',
    note: 'Requer Go 1.27 ou mais novo.',
    start: 'Começar',
    numbers: 'Ver os números',
    by: 'por versatile.sh',
    copy: 'Copiar o comando',
    copied: 'Copiado',
  },
  race: {
    lines: ['Mesmo trabalho, mesmos achados.', 'Uma fração do tempo.'],
    lead: 'Cada linha é uma execução medida num projeto Go público num commit fixo, quatro núcleos físicos, mediana das execuções. Um ganho só é declarado onde as duas ferramentas deram os mesmos achados; as outras linhas são contexto.',
    report: 'Todos os benchmarks do vxlint',
    method: 'Como é medido',
  },
  grid: {
    lines: ['Uma toolchain,', 'construída uma ferramenta por vez.'],
    lead: 'Cada parte do vxc mostra seu estado. Só o vxlint e o vxbench rodam hoje; o resto é o plano, dito como plano.',
  },
  how: {
    lines: ['Um parse.', 'Todas as regras.'],
    steps: [
      { title: 'Percorrer', text: 'Lista os arquivos que go list ./... veria, para em módulos aninhados e pula testdata, vendor e pastas ocultas.' },
      { title: 'Ler', text: 'Um worker por núcleo carrega cada arquivo sob as restrições de build da plataforma e faz o parse uma vez.' },
      { title: 'Checar', text: 'Cada regra de sintaxe roda nessa árvore. Uma regra nunca vê tipos, então nada é compilado.' },
      { title: 'Relatar', text: 'Os achados são ordenados por arquivo, linha e coluna, então a saída é a mesma em toda execução.' },
    ],
    output: 'No cobra, 576 achados e um resumo na saída de erro:',
  },
  faq: {
    lines: ['Perguntas,', 'respostas diretas.'],
    items: [
      {
        q: 'O vxlint substitui o golangci-lint?',
        a: 'Não. O vxlint traz oito regras de sintaxe e a nolint-unused. Regras tipadas, correção automática e integração com editores não estão nesta versão, então o golangci-lint continua rodando as checagens tipadas.',
      },
      {
        q: 'Quais regras ele roda?',
        a: 'doc-comment, adr-ref, clock-seam, env-root e layout; no-init, forbid-call e deny-import, os linters só de sintaxe gochecknoinits, forbidigo e depguard; e nolint-unused, desligada por padrão.',
      },
      {
        q: 'Por que é tão mais rápido?',
        a: 'Uma regra de sintaxe precisa de um arquivo lido, não de pacotes carregados. O vxlint nunca checa tipos, então nunca compila uma dependência, e pula corpos de função que nenhuma regra lê.',
      },
      {
        q: 'Como rodo no CI?',
        a: 'Rode vxlint -full-parse, para que um erro de sintaxe dentro de um corpo de função seja relatado, e escolha -format github para anotações ou -format sarif para code scanning. Saída 1 quer dizer achados de erro; saída 2, uma falha.',
      },
    ],
  },
  close: {
    lines: ['Lint antes do commit.', 'Já terminou.'],
    lead: 'Instale o vxlint, rode num módulo e leia os achados no tempo de olhar para o terminal.',
    start: 'Ler o guia rápido',
    discord: 'Entrar no Discord',
  },
  footer: {
    docs: 'Docs',
    tools: 'Ferramentas',
    project: 'Projeto',
    by: 'O vxc é feito pela versatile.sh.',
    changelog: 'Versões',
    license: 'Licença MIT',
    security: 'Segurança',
  },
  notFound: { title: 'Página não encontrada', back: 'Voltar para a documentação' },
};

export const ui: Record<Lang, Strings> = { en, 'pt-br': ptBr };

export function pick<T>(table: Record<Lang, T>, lang: Lang): T {
  return table[lang];
}
