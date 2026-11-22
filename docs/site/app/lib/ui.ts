import type { Lang } from './i18n';
import type { Status } from './source';
import type { GridCopy } from '@/components/bench-grid';

type Tool = { id: string; name: string; what: string; status: Status; href: string };

type Strings = {
  nav: { guide: string; tools: string; learn: string; contribute: string; benchmarks: string };
  status: Record<Status, string>;
  tools: Tool[];
  meta: { title: string; description: string };
  hero: { lines: [string, string]; lead: string; note: string; start: string; numbers: string; by: string; copy: string; copied: string };
  race: { lines: [string, string]; lead: string; report: string; method: string };
  bench: GridCopy;
  grid: { lines: [string, string]; lead: string };
  how: { lines: [string, string]; steps: { title: string; text: string }[]; output: string };
  faq: { lines: [string, string]; items: { q: string; a: string }[] };
  close: { lines: [string, string]; lead: string; start: string; discord: string };
  footer: { docs: string; tools: string; project: string; by: string; changelog: string; license: string; security: string };
  notFound: { title: string; back: string };
};

const en: Strings = {
  nav: { guide: 'Guide', tools: 'Tools', learn: 'Learn', contribute: 'Contribute', benchmarks: 'Benchmarks' },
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
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatter', status: 'planned', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Runs only the tests a change affects', status: 'research', href: '/docs/guide/test-runner' },
    { id: 'vxbench', name: 'vxbench', what: 'Benchmarks and probes for the suite', status: 'developer', href: '/docs/guide/bench' },
    { id: 'parser', name: 'Parser', what: 'Scanner and shallow parse', status: 'internal', href: '/docs/guide/parser' },
    { id: 'type-checker', name: 'Type checker', what: 'Tier T: typed rules on resident packages', status: 'planned', href: '/docs/guide/type-checker' },
    { id: 'resolver', name: 'Resolver', what: 'Module paths and build constraints', status: 'internal', href: '/docs/guide/resolver' },
    { id: 'transformer', name: 'Transformer', what: 'Source-to-source rewrites', status: 'research', href: '/docs/guide/transformer' },
    { id: 'minifier', name: 'Minifier', what: 'Smaller Go output', status: 'research', href: '/docs/guide/minifier' },
  ],
  meta: {
    title: 'vxc: high-performance Go tools',
    description:
      'High-performance Go tools: lint, format and test in milliseconds. vxlint runs syntax rules per file with no package loading, 14x to 28x faster than golangci-lint on the same work.',
  },
  hero: {
    lines: ['High-performance Go tools.', 'Lint in milliseconds.'],
    lead: 'vxc is a suite of Go tools, each its own binary. vxlint ships today: it runs syntax rules on each file as soon as it is parsed, with no package loading and no type checking.',
    note: 'vxfmt and vxtest are planned. Requires Go 1.27 or later.',
    start: 'Get started',
    numbers: 'See the benchmarks',
    by: 'by versatile.sh',
    copy: 'Copy the command',
    copied: 'Copied',
  },
  race: {
    lines: ['Same work, same findings.', 'A fraction of the time.'],
    lead: 'Every row is a measured run on a public Go project at a pinned commit, four physical cores, median of the runs. A speedup is claimed only where both tools reported the same findings; the other rows are context.',
    report: 'Open the full report',
    method: 'How it is measured',
  },
  bench: {
    family: { lint: 'Linters', fmt: 'Formatters' },
    scenario: { warm: 'Warm build cache', cold: 'Empty cache (cold)', cached: 'Result cache (hot)' },
    scenarioNote: {
      warm: "The Go build cache is full, as on a developer's machine after the first run. golangci-lint's own result cache was cleaned before every run.",
      cold: 'Every cache emptied first, as on a fresh CI runner. vxlint has no cache, so it pays nothing extra.',
      cached: 'A re-run that hits a tool\'s cache of previous results.',
    },
    corpus: 'Corpus',
    cols: { tool: 'Tool', work: 'Work', time: 'Wall time', speedup: 'Speedup', cpu: 'CPU time', ram: 'Peak RAM', findings: 'Findings', cores: 'Cores' },
    groups: { same: 'Same work', other: 'Different rule sets', parser: 'Parser only' },
    titles: {
      'golangci-equal-2026-11-22': 'no-init, forbid-call and deny-import against golangci-lint 2.15.0 running gochecknoinits, forbidigo and depguard',
      'verify-2026-11-22': 'The five go-lint rules (doc-comment, adr-ref, clock-seam, env-root, layout) against vlint',
      'v0.1.0': 'doc-comment against vlint -doccomment, vxlint 0.1.0',
      other: 'Each tool runs its own rules: context, never a ratio',
      parser: 'Walk, load and parse every file, no rule',
    },
    notMeasured: 'not measured',
    noCache: 'no cache',
    baseline: 'baseline',
    sameFindings: 'same findings as the baseline',
    killed: 'stopped (memory cap)',
    cachedEmpty: "Not measured for any Go tool yet. golangci-lint's result cache was cleaned before every warm run on purpose, and vxlint has no cache. A content-hash cache for vxlint is on the roadmap.",
    fmtIntro: 'vxfmt is planned and has no code. These are the formatters it will be measured against, with the protocol already written; none has been timed yet, so every cell says so.',
    fmtPlanned: 'Planned: no design and no code yet',
    fmtWhy: 'Why it is a peer',
    corpora: {
      cobra: 'library for building Go command-line apps',
      etcd: 'distributed key-value store behind Kubernetes',
      hugo: 'static site generator',
      prometheus: 'monitoring system and time-series database',
      kubernetes: 'container orchestrator, the largest corpus',
    },
    goFiles: 'Go files',
    pinned: 'commit',
    machine: 'Machine',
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
        a: 'doc-comment, adr-ref, clock-seam, env-root and layout from go-lint; no-init, forbid-call and deny-import, the syntax-only linters gochecknoinits, forbidigo and depguard; and nolint-unused, off by default.',
      },
      {
        q: 'Why is it so much faster?',
        a: 'A syntax rule needs one parsed file, not loaded packages. vxlint never type-checks, so it never compiles a dependency, and it skips function bodies no rule reads.',
      },
      {
        q: 'How do I run it in CI?',
        a: 'Run vxlint -full-parse, so a syntax error inside a function body is reported, and pick -format github for annotations or -format sarif for code scanning. Exit 1 means error findings; exit 2 means a failure.',
      },
      {
        q: 'Is there a formatter or a test runner?',
        a: 'Not yet. vxfmt is planned and vxtest is in research; neither binary exists. Their pages say what each is meant to do.',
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
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatador', status: 'planned', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Roda só os testes que uma mudança afeta', status: 'research', href: '/docs/guide/test-runner' },
    { id: 'vxbench', name: 'vxbench', what: 'Benchmarks e sondas da suíte', status: 'developer', href: '/docs/guide/bench' },
    { id: 'parser', name: 'Parser', what: 'Scanner e parse raso', status: 'internal', href: '/docs/guide/parser' },
    { id: 'type-checker', name: 'Verificador de tipos', what: 'Camada T: regras tipadas sobre pacotes residentes', status: 'planned', href: '/docs/guide/type-checker' },
    { id: 'resolver', name: 'Resolver', what: 'Caminhos de módulo e restrições de build', status: 'internal', href: '/docs/guide/resolver' },
    { id: 'transformer', name: 'Transformer', what: 'Reescritas de código para código', status: 'research', href: '/docs/guide/transformer' },
    { id: 'minifier', name: 'Minifier', what: 'Saída Go menor', status: 'research', href: '/docs/guide/minifier' },
  ],
  meta: {
    title: 'vxc: ferramentas Go de alto desempenho',
    description:
      'Ferramentas Go de alto desempenho: lint, formatação e testes em milissegundos. O vxlint roda regras de sintaxe por arquivo sem carregar pacotes, de 14x a 28x mais rápido que o golangci-lint no mesmo trabalho.',
  },
  hero: {
    lines: ['Ferramentas Go de alto desempenho.', 'Lint em milissegundos.'],
    lead: 'O vxc é uma suíte de ferramentas Go, cada uma com seu binário. O vxlint já está pronto: ele roda regras de sintaxe em cada arquivo assim que o arquivo é lido, sem carregar pacotes e sem checar tipos.',
    note: 'vxfmt e vxtest estão planejados. Requer Go 1.27 ou mais novo.',
    start: 'Começar',
    numbers: 'Ver os números',
    by: 'por versatile.sh',
    copy: 'Copiar o comando',
    copied: 'Copiado',
  },
  race: {
    lines: ['Mesmo trabalho, mesmos achados.', 'Uma fração do tempo.'],
    lead: 'Cada linha é uma execução medida num projeto Go público num commit fixo, quatro núcleos físicos, mediana das execuções. Um ganho só é declarado onde as duas ferramentas deram os mesmos achados; as outras linhas são contexto.',
    report: 'Abrir o relatório completo',
    method: 'Como é medido',
  },
  bench: {
    family: { lint: 'Linters', fmt: 'Formatadores' },
    scenario: { warm: 'Cache de build quente', cold: 'Cache vazio (frio)', cached: 'Cache de resultados' },
    scenarioNote: {
      warm: 'O cache de build do Go está cheio, como na máquina de quem desenvolve depois da primeira execução. O cache de resultados do golangci-lint foi limpo antes de cada execução.',
      cold: 'Todos os caches esvaziados antes, como num runner de CI novo. O vxlint não tem cache, então não paga nada a mais.',
      cached: 'Uma nova execução que aproveita o cache de resultados anteriores de uma ferramenta.',
    },
    corpus: 'Corpus',
    cols: { tool: 'Ferramenta', work: 'Trabalho', time: 'Tempo de parede', speedup: 'Ganho', cpu: 'Tempo de CPU', ram: 'Pico de RAM', findings: 'Achados', cores: 'Núcleos' },
    groups: { same: 'Mesmo trabalho', other: 'Conjuntos de regras diferentes', parser: 'Só o parser' },
    titles: {
      'golangci-equal-2026-11-22': 'no-init, forbid-call e deny-import contra o golangci-lint 2.15.0 rodando gochecknoinits, forbidigo e depguard',
      'verify-2026-11-22': 'As cinco regras do go-lint (doc-comment, adr-ref, clock-seam, env-root, layout) contra o vlint',
      'v0.1.0': 'doc-comment contra vlint -doccomment, vxlint 0.1.0',
      other: 'Cada ferramenta roda as próprias regras: contexto, nunca uma razão',
      parser: 'Percorrer, carregar e fazer o parse de cada arquivo, sem regra',
    },
    notMeasured: 'não medido',
    noCache: 'sem cache',
    baseline: 'referência',
    sameFindings: 'mesmos achados da referência',
    killed: 'interrompido (limite de memória)',
    cachedEmpty: 'Ainda não medido para nenhuma ferramenta Go. O cache de resultados do golangci-lint foi limpo de propósito antes de cada execução quente, e o vxlint não tem cache. Um cache por hash de conteúdo para o vxlint está no roadmap.',
    fmtIntro: 'O vxfmt está planejado e não tem código. Estes são os formatadores contra os quais ele será medido, com o protocolo já escrito; nenhum foi medido ainda, então cada célula diz isso.',
    fmtPlanned: 'Planejado: sem design e sem código',
    fmtWhy: 'Por que é um par',
    corpora: {
      cobra: 'biblioteca para criar apps de linha de comando em Go',
      etcd: 'banco chave-valor distribuído usado pelo Kubernetes',
      hugo: 'gerador de sites estáticos',
      prometheus: 'sistema de monitoramento e banco de séries temporais',
      kubernetes: 'orquestrador de contêineres, o maior corpus',
    },
    goFiles: 'arquivos Go',
    pinned: 'commit',
    machine: 'Máquina',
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
        a: 'doc-comment, adr-ref, clock-seam, env-root e layout do go-lint; no-init, forbid-call e deny-import, os linters só de sintaxe gochecknoinits, forbidigo e depguard; e nolint-unused, desligada por padrão.',
      },
      {
        q: 'Por que é tão mais rápido?',
        a: 'Uma regra de sintaxe precisa de um arquivo lido, não de pacotes carregados. O vxlint nunca checa tipos, então nunca compila uma dependência, e pula corpos de função que nenhuma regra lê.',
      },
      {
        q: 'Como rodo no CI?',
        a: 'Rode vxlint -full-parse, para que um erro de sintaxe dentro de um corpo de função seja relatado, e escolha -format github para anotações ou -format sarif para code scanning. Saída 1 quer dizer achados de erro; saída 2, uma falha.',
      },
      {
        q: 'Existe um formatador ou um executor de testes?',
        a: 'Ainda não. O vxfmt está planejado e o vxtest em pesquisa; nenhum dos dois binários existe. As páginas deles dizem o que cada um deve fazer.',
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
