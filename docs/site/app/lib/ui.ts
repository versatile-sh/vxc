import type { Lang } from './i18n';
import { isToolListed, isToolShown } from '../../src/visibility';
import type { Status } from './source';

type Spot = { lines: [string, string]; lead: string; points: string[]; commands: string[] };

type Tool = { id: string; name: string; what: string; status: Status; href: string };

type Strings = {
  nav: { guide: string; tools: string; learn: string; contribute: string; benchmarks: string };
  sidebar: { introduction: string; configure: string; features: string; migration: string; reference: string; resources: string; contribute: string; overview: string; rules: string; linters: string; results: string };
  status: Record<Status, string>;
  tools: Tool[];
  meta: { title: string; description: string };
  hero: { lines: [string, string]; lead: string; note: string; start: string; numbers: string; github: string; by: string; copy: string; copied: string; install: string; scroll: string; tabs: Record<'go' | 'mise' | 'script' | 'brew', string>; coming: string };
  race: { lines: [string, string]; lead: string; report: string; method: string; gridLink: string };
  savings: { lines: [string, string]; lead: string };
  acceptance: { lines: [string, string]; fallback: [string, string]; lead: string; leadFallback: string };
  suite: { lines: [string, string]; lead: string; rail: string; same: string; guide: string; bench: string; cpu: string; cpuUnit: string };
  parity: { lines: [string, string]; lead: string; tool: string; peer: string; on: string; proof: string; partial: string };
  grid: { lines: [string, string]; lead: string };
  how: { lines: [string, string]; steps: { title: string; text: string }[]; output: string };
  faq: { lines: [string, string]; items: { q: string; a: string; tool?: string }[] };
  close: { lines: [string, string]; lead: string; start: string; discord: string };
  footer: { docs: string; tools: string; project: string; by: string; changelog: string; license: string; security: string };
  notFound: { title: string; back: string };
  spotlight: { fmt: Spot; guide: string; bench: string };
  family: { lines: [string, string]; lead: string; more: string; items: { id: string; name: string; what: string; href: string; preview: boolean }[] };
  preview: string;
};

const en: Strings = {
  nav: { guide: 'Guide', tools: 'Tools', learn: 'Learn', contribute: 'Contribute', benchmarks: 'Benchmarks' },
  sidebar: { introduction: 'Introduction', configure: 'Configure and integrate', features: 'Features', migration: 'Migration', reference: 'Reference', resources: 'Resources', contribute: 'Contribute', overview: 'Overview', rules: 'Rules', linters: 'Linters', results: 'All benchmark results' },
  status: {
    available: 'Available',
    preview: 'Preview',
    developer: 'Developer tool',
    internal: 'Inside vxlint',
    planned: 'Planned',
    research: 'In research',
    'coming-soon': 'Coming soon',
  },
  tools: [
    { id: 'vxlint', name: 'vxlint', what: 'Linter: syntax rules per file, in parallel', status: 'available', href: '/docs/guide/linter' },
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatter: gofmt, gofumpt, goimports, gci and golines in one pass, byte-identical', status: 'available', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Runs go test on only the packages a change can affect', status: 'preview', href: '/docs/guide/test-runner' },
  ],
  meta: {
    title: 'vxc: high-performance Go tools',
    description:
      'A suite of Go tools on one parser and one package loader: vxlint lints and vxfmt formats byte for byte like gofmt, gofumpt and goimports. Every number on the page is a recorded run.',
  },
  hero: {
    lines: ['High-performance Go tools.', 'Lint and format. Same output.'],
    lead: 'Lint and format Go on one parser and one package loader. Put {vxlint} or {vxfmt} beside the tools you run today, or run either through the vxc command. Every bar of the chart is one recorded run, and its caption names the record or the CI run.',
    note: 'Installing needs Go {go} or later (an older Go fetches the toolchain by itself); the code you check can target any Go version.',
    start: 'Get started',
    numbers: 'See the benchmarks',
    github: 'GitHub',
    by: 'by versatile.sh',
    copy: 'Copy the command',
    copied: 'Copied',
    scroll: 'Scroll down',
    install: 'Install',
    tabs: { go: 'go install', mise: 'mise', script: 'Install script', brew: 'Homebrew' },
    coming: 'Coming with the first release that ships prebuilt binaries, which need no Go at all. Until then, use go install.',
  },
  race: {
    lines: ['Same work, same findings.', 'A fraction of the time.'],
    lead: 'Every row is a measured run on a public Go project at a pinned commit, four physical cores, median of the runs. A speedup is claimed only where both tools reported the same findings; the other rows are context.',
    report: 'All vxlint benchmarks',
    method: 'How it is measured',
    gridLink: 'Benchmark grid',
  },
  acceptance: {
    lines: ['{total} public repositories, their own config.', 'Faster on {faster} of {comparable}, slower on none.'],
    fallback: ['{total} public repositories, their own config.', 'Timed where the findings match.'],
    lead: 'golangci-lint {peer} and vxlint on pinned commits of {total} popular Go repositories, each on its own config, on GitHub-hosted runners. A repository is timed only where both report the same findings: {comparable} are. With empty caches and after a one-file edit, vxlint used less wall and CPU time on {faster} of them beyond the noise band and more on none; the other {unjudged} ran on a toolchain with no noise band and are not judged. The rerun row and the memory column show where it is not ahead.',
    leadFallback: 'golangci-lint {peer} and vxlint on pinned commits of {total} popular Go repositories, each on its own config, on GitHub-hosted runners. A repository is timed only where both report the same findings: {comparable} are. Each cell gives the median ratio and how the repositories split.',
  },
  savings: {
    lines: ['A month of waiting on CI,', 'given back.'],
    lead: 'Put in your team. Every second below comes from a recorded run of the tool and its peer, named with its repository and its record ids or CI run; change the scenario of a step to see another recorded case.',
  },
  suite: {
    lines: ['Two tools, one install.', 'Use one, or both.'],
    lead: 'Each tool is its own binary and runs beside the tools you have, so you can start with the slowest step of your pipeline. The vxc command runs any of them.',
    rail: 'Tools',
    same: 'Same output as',
    guide: 'Read the guide',
    bench: 'Benchmarks',
    cpu: 'CPU time of the same runs',
    cpuUnit: 'user plus system, lower is better',
  },
  parity: {
    lines: ['Same output,', 'proven before any number.'],
    lead: 'A speed claim counts only where both tools gave the same result. Each pair below is checked by a parity test on public repositories, and the command runs it again.',
    tool: 'Tool',
    peer: 'Checked against',
    on: 'Same result on',
    proof: 'Run it again',
    partial: 'partial',
  },
  grid: {
    lines: ['One toolchain,', 'built one tool at a time.'],
    lead: 'Every part of vxc carries its status. vxlint and vxfmt run today; the rest of the plan stays marked as a plan.',
  },
  how: {
    lines: ['Parse once.', 'Run every rule.'],
    steps: [
      { title: 'Walk', text: 'Lists the files go list ./... would see, stops at nested modules and skips testdata, vendor and hidden folders.' },
      { title: 'Parse', text: 'One worker per core loads each file under the build constraints of the platform and parses it once.' },
      { title: 'Check', text: 'Every syntax rule runs on that tree. A syntax rule never sees types, so nothing is compiled; typed analyzers run with -typed or, with no config file, as the golangci-lint default set.' },
      { title: 'Report', text: 'Findings are sorted by file, line and column, so the output is the same on every run.' },
    ],
    output: 'On cobra, 576 findings and a summary on standard error:',
  },
  faq: {
    lines: ['Questions,', 'answered plainly.'],
    items: [
      {
        q: 'What is vxc?',
        a: 'A suite of Go developer tools built on one parser and one package loader. Each tool is its own binary, and the vxc command runs any of them: vxc lint, vxc fmt.',
      },
      {
        q: 'Which tools exist today?',
        a: 'vxlint, the linter; vxfmt, the formatter. The parser and the package loader ship inside them, not as tools of their own. Anything else stays off this site until it ships.',
      },
      {
        q: 'Does vxfmt match gofmt and gofumpt byte for byte?',
        a: 'Yes, at pinned versions. Its conformance run puts 150 scenarios through vxfmt and through gofmt, gofmt -s, gofumpt and goimports: 150 of 150 equal for each, no divergence. On cobra, etcd, prometheus, hugo and kubernetes no file differs.',
      },
      {
        tool: 'vxtest',
        q: 'How does vxtest pick the tests to run?',
        a: 'It lists the files changed since the merge base with --base (origin/main by default), loads the package graph, and runs go test on every package that owns a changed file and every package whose tests import one. When it cannot be sure (no git history, a go.mod or go.sum change beyond a version bump, a module that fails to load) it runs every package and says why.',
      },
      {
        q: 'Is it safe to switch?',
        a: 'Every speed claim is made only where both tools gave the same result, and each tool runs a conformance matrix against its peers: vxlint against golangci-lint, 189 of 204 scenarios equal and 15 documented divergences; the loader against go list, 135 of 135; the parser against go/parser, 154 of 162 with 8 documented divergences. No scenario fails.',
      },
      {
        q: 'How do I install it?',
        a: 'go install vxc.versatile.sh/cmd/vxc@latest installs the vxc command; each tool also installs on its own. Installing needs Go {go} or later; the code you check can target any Go version. An install script and Homebrew, with prebuilt binaries, are coming.',
      },
      {
        q: 'Does vxlint replace golangci-lint?',
        a: 'Not yet in full. Of the 115 golangci-lint linters, 57 run native, 57 run hosted and 1 is partial, each under its golangci-lint name, and 5 of its 6 formatters are in vxfmt; the 160 checks of staticcheck and the go vet passes run with -typed. A fixer, editor integration and the swaggo formatter are not in this release, so golangci-lint still runs those.',
      },
      {
        q: 'Why is it so much faster?',
        a: "A syntax rule needs one parsed file, not loaded packages. A run of the syntax rules never type-checks, so it never compiles a dependency, and it skips function bodies no rule reads. The typed analyzers run with -typed, or as golangci-lint's default set when no config file exists, and check packages one at a time against a persistent cache.",
      },
      {
        q: 'How do I run it in CI?',
        a: 'Run vxlint, which reports a syntax error inside a function body with or without -full-parse, and pick -format github for annotations or -format sarif for code scanning. Exit 1 means error findings; exit 2 means a failure, and 3, 4, 5 and 7 follow golangci-lint.',
      },
    ],
  },
  close: {
    lines: ['Lint before you commit.', 'It is already done.'],
    lead: 'Install vxc, run vxc lint and vxc fmt on a module, and read the result in the time it takes to look at the terminal.',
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
  spotlight: {
    fmt: {
      lines: ['Format once.', 'Byte for byte the same.'],
      lead: 'vxfmt runs gofmt, gofumpt, goimports, gci and golines in one pass over one parsed tree, and writes the bytes those tools write. Replace the chain of formatters in your pipeline with one command.',
      points: [
        'Its conformance run puts 150 scenarios through vxfmt and through gofmt, gofmt -s, gofumpt and goimports: 150 of 150 equal for each.',
        'On cobra, etcd, prometheus, hugo and kubernetes no file differs.',
        'The chart shows the second run, in CI or the editor, where nothing changed: a recorded run, with the same files reported.',
      ],
      commands: ['vxfmt -l .', 'vxfmt -w .', 'vxfmt migrate'],
    },
    guide: 'Read the guide',
    bench: 'Benchmarks',
  },
  family: {
    lines: ['Also from versatile.sh.', 'In preview.'],
    lead: 'Tools that are public but have no release yet. Their flags and output can change, and none has a published benchmark.',
    more: 'More from versatile.sh',
    items: [
      { id: 'vxtest', name: 'vxtest', what: 'Runs go test on only the packages a change can affect', href: '/docs/guide/test-runner', preview: true },
      { id: 'vtc', name: 'vtc', what: 'Test orchestrator', href: 'https://github.com/versatile-sh/vtc', preview: true },
      { id: 'shinsoku', name: 'shinsoku', what: 'Task runner', href: 'https://github.com/versatile-sh/shinsoku', preview: true },
      { id: 'versatile', name: 'versatile.sh', what: 'The team and everything it builds', href: 'https://versatile.sh', preview: false },
    ],
  },
  preview: 'Its flags, configuration and output can change between releases, and it has no published benchmark.',
};

const ptBr: Strings = {
  nav: { guide: 'Guia', tools: 'Ferramentas', learn: 'Aprender', contribute: 'Contribuir', benchmarks: 'Benchmarks' },
  sidebar: { introduction: 'Introdução', configure: 'Configurar e integrar', features: 'Funcionalidades', migration: 'Migração', reference: 'Referência', resources: 'Recursos', contribute: 'Contribuir', overview: 'Visão geral', rules: 'Regras', linters: 'Linters', results: 'Todos os resultados' },
  status: {
    available: 'Disponível',
    preview: 'Prévia',
    developer: 'Ferramenta de desenvolvimento',
    internal: 'Dentro do vxlint',
    planned: 'Planejado',
    research: 'Em pesquisa',
    'coming-soon': 'Em breve',
  },
  tools: [
    { id: 'vxlint', name: 'vxlint', what: 'Linter: regras de sintaxe por arquivo, em paralelo', status: 'available', href: '/docs/guide/linter' },
    { id: 'vxfmt', name: 'vxfmt', what: 'Formatador: gofmt, gofumpt, goimports, gci e golines em uma passada, idêntico byte a byte', status: 'available', href: '/docs/guide/formatter' },
    { id: 'vxtest', name: 'vxtest', what: 'Roda go test só nos pacotes que uma mudança pode afetar', status: 'preview', href: '/docs/guide/test-runner' },
  ],
  meta: {
    title: 'vxc: ferramentas Go de alto desempenho',
    description:
      'Uma suíte de ferramentas Go sobre um parser e um carregador de pacotes: o vxlint faz lint e o vxfmt formata byte a byte como gofmt, gofumpt e goimports. Todo número da página é uma execução registrada.',
  },
  hero: {
    lines: ['Ferramentas Go de alto desempenho.', 'Lint e formatação. Mesma saída.'],
    lead: 'Lint e formatação de Go sobre um parser e um carregador de pacotes. Coloque o {vxlint} ou o {vxfmt} ao lado das ferramentas que você já roda, ou rode qualquer um pelo comando vxc. Cada barra do gráfico é uma execução registrada, e a legenda nomeia o registro ou a execução de CI.',
    note: 'Instalar pede Go {go} ou mais novo (um Go mais antigo baixa a toolchain sozinho); o código que você checa pode mirar qualquer versão do Go.',
    start: 'Começar',
    numbers: 'Ver os benchmarks',
    github: 'GitHub',
    by: 'por versatile.sh',
    copy: 'Copiar o comando',
    copied: 'Copiado',
    scroll: 'Rolar para baixo',
    install: 'Instalar',
    tabs: { go: 'go install', mise: 'mise', script: 'Script de instalação', brew: 'Homebrew' },
    coming: 'Chega com a primeira versão que publicar binários prontos, que não precisam de Go. Até lá, use go install.',
  },
  race: {
    lines: ['Mesmo trabalho, mesmos achados.', 'Uma fração do tempo.'],
    lead: 'Cada linha é uma execução medida num projeto Go público num commit fixo, quatro núcleos físicos, mediana das execuções. Um ganho só é declarado onde as duas ferramentas deram os mesmos achados; as outras linhas são contexto.',
    report: 'Todos os benchmarks do vxlint',
    gridLink: 'Grade de benchmarks',
    method: 'Como é medido',
  },
  acceptance: {
    lines: ['{total} repositórios públicos, com a própria config.', 'Mais rápido em {faster} de {comparable}, mais lento em nenhum.'],
    fallback: ['{total} repositórios públicos, com a própria config.', 'Medidos onde os achados batem.'],
    lead: 'golangci-lint {peer} e vxlint em commits fixos de {total} repositórios Go populares, cada um com a própria config, em runners hospedados do GitHub. Um repositório só é cronometrado quando os dois apontam os mesmos achados: são {comparable}. Com caches vazios e depois de editar um arquivo, o vxlint gastou menos tempo de parede e de CPU em {faster} deles além da faixa de ruído e mais em nenhum; os outros {unjudged} rodaram num toolchain sem faixa de ruído e não são julgados. A linha da nova execução e a coluna de memória mostram onde ele não fica à frente.',
    leadFallback: 'golangci-lint {peer} e vxlint em commits fixos de {total} repositórios Go populares, cada um com a própria config, em runners hospedados do GitHub. Um repositório só é cronometrado quando os dois apontam os mesmos achados: são {comparable}. Cada célula traz a razão mediana e como os repositórios se dividem.',
  },
  savings: {
    lines: ['Um mês esperando o CI,', 'de volta para o time.'],
    lead: 'Coloque o seu time. Cada segundo abaixo vem de uma execução registrada da ferramenta e do par, citada com o repositório e os ids dos registros ou a execução de CI; troque o cenário de uma etapa para ver outro caso registrado.',
  },
  suite: {
    lines: ['Duas ferramentas, uma instalação.', 'Use uma, ou as duas.'],
    lead: 'Cada ferramenta é um binário próprio e roda ao lado das ferramentas que você já tem, então você pode começar pelo passo mais lento do seu pipeline. O comando vxc roda qualquer uma.',
    rail: 'Ferramentas',
    same: 'Mesma saída que',
    guide: 'Ler o guia',
    bench: 'Benchmarks',
    cpu: 'Tempo de CPU das mesmas execuções',
    cpuUnit: 'usuário mais sistema, menor é melhor',
  },
  parity: {
    lines: ['Mesma saída,', 'provada antes de qualquer número.'],
    lead: 'Um ganho de velocidade só conta onde as duas ferramentas deram o mesmo resultado. Cada par abaixo é checado por um teste de paridade em repositórios públicos, e o comando roda de novo.',
    tool: 'Ferramenta',
    peer: 'Checado contra',
    on: 'Mesmo resultado em',
    proof: 'Rodar de novo',
    partial: 'parcial',
  },
  grid: {
    lines: ['Uma toolchain,', 'construída uma ferramenta por vez.'],
    lead: 'Cada parte do vxc mostra seu estado. O vxlint e o vxfmt rodam hoje; o resto do plano continua marcado como plano.',
  },
  how: {
    lines: ['Um parse.', 'Todas as regras.'],
    steps: [
      { title: 'Percorrer', text: 'Lista os arquivos que go list ./... veria, para em módulos aninhados e pula testdata, vendor e pastas ocultas.' },
      { title: 'Ler', text: 'Um worker por núcleo carrega cada arquivo sob as restrições de build da plataforma e faz o parse uma vez.' },
      { title: 'Checar', text: 'Cada regra de sintaxe roda nessa árvore. Uma regra de sintaxe nunca vê tipos, então nada é compilado; os analisadores tipados rodam com -typed ou, sem arquivo de configuração, como o conjunto padrão do golangci-lint.' },
      { title: 'Relatar', text: 'Os achados são ordenados por arquivo, linha e coluna, então a saída é a mesma em toda execução.' },
    ],
    output: 'No cobra, 576 achados e um resumo na saída de erro:',
  },
  faq: {
    lines: ['Perguntas,', 'respostas diretas.'],
    items: [
      {
        q: 'O que é o vxc?',
        a: 'Uma suíte de ferramentas Go sobre um parser e um carregador de pacotes próprios. Cada ferramenta é um binário, e o comando vxc roda qualquer uma: vxc lint, vxc fmt.',
      },
      {
        q: 'Quais ferramentas existem hoje?',
        a: 'O vxlint, o linter; o vxfmt, o formatador. O parser e o carregador de pacotes vêm dentro delas, não como ferramentas à parte. O resto fica fora deste site até ser lançado.',
      },
      {
        q: 'O vxfmt bate byte a byte com gofmt e gofumpt?',
        a: 'Sim, em versões fixas. A rodada de conformidade passa 150 cenários pelo vxfmt e por gofmt, gofmt -s, gofumpt e goimports: 150 de 150 iguais em cada um, sem divergência. Em cobra, etcd, prometheus, hugo e kubernetes nenhum arquivo difere.',
      },
      {
        tool: 'vxtest',
        q: 'Como o vxtest escolhe os testes?',
        a: 'Ele lista os arquivos alterados desde a base de merge com --base (origin/main por padrão), carrega o grafo de pacotes e roda go test em cada pacote dono de um arquivo alterado e em cada pacote cujos testes importam um deles. Quando não tem certeza (sem histórico git, mudança no go.mod ou no go.sum além de uma troca de versão, módulo que não carrega), roda todos os pacotes e diz por quê.',
      },
      {
        q: 'É seguro trocar?',
        a: 'Todo ganho de velocidade só é declarado onde as duas ferramentas deram o mesmo resultado, e cada ferramenta roda uma matriz de conformidade contra os pares: vxlint contra golangci-lint, 189 de 204 cenários iguais e 15 divergências documentadas; o carregador contra go list, 135 de 135; o parser contra go/parser, 154 de 162 com 8 divergências documentadas. Nenhum cenário falha.',
      },
      {
        q: 'Como instalo?',
        a: 'go install vxc.versatile.sh/cmd/vxc@latest instala o comando vxc; cada ferramenta também se instala sozinha. Instalar pede Go {go} ou mais novo; o código que você checa pode mirar qualquer versão do Go. Um script de instalação e o Homebrew, com binários prontos, estão chegando.',
      },
      {
        q: 'O vxlint substitui o golangci-lint?',
        a: 'Ainda não por completo. Dos 115 linters do golangci-lint, 57 rodam nativos, 57 rodam hospedados e 1 é parcial, cada um com o nome que tem no golangci-lint, e 5 dos 6 formatadores estão no vxfmt; as 160 verificações do staticcheck e as passadas do go vet rodam com -typed. Correção automática, integração com editores e o formatador swaggo não estão nesta versão, então o golangci-lint continua rodando esses.',
      },
      {
        q: 'Por que é tão mais rápido?',
        a: 'Uma regra de sintaxe precisa de um arquivo lido, não de pacotes carregados. Uma execução das regras de sintaxe nunca checa tipos, então nunca compila uma dependência, e pula corpos de função que nenhuma regra lê. Os analisadores tipados rodam com -typed, ou como o conjunto padrão do golangci-lint quando não há arquivo de configuração, e checam os pacotes um por vez contra um cache persistente.',
      },
      {
        q: 'Como rodo no CI?',
        a: 'Rode vxlint, que relata um erro de sintaxe dentro de um corpo de função com ou sem -full-parse, e escolha -format github para anotações ou -format sarif para code scanning. Saída 1 quer dizer achados de erro; saída 2, uma falha, e 3, 4, 5 e 7 seguem o golangci-lint.',
      },
    ],
  },
  close: {
    lines: ['Lint antes do commit.', 'Já terminou.'],
    lead: 'Instale o vxc, rode vxc lint e vxc fmt num módulo e leia o resultado no tempo de olhar para o terminal.',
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
  spotlight: {
    fmt: {
      lines: ['Formate uma vez.', 'Byte a byte igual.'],
      lead: 'O vxfmt roda gofmt, gofumpt, goimports, gci e golines em uma passada sobre uma árvore lida uma vez, e escreve os mesmos bytes que essas ferramentas escrevem. Troque a cadeia de formatadores do seu pipeline por um comando.',
      points: [
        'A rodada de conformidade passa 150 cenários pelo vxfmt e por gofmt, gofmt -s, gofumpt e goimports: 150 de 150 iguais em cada um.',
        'Em cobra, etcd, prometheus, hugo e kubernetes nenhum arquivo difere.',
        'O gráfico mostra a segunda execução, no CI ou no editor, em que nada mudou: uma execução registrada, apontando os mesmos arquivos.',
      ],
      commands: ['vxfmt -l .', 'vxfmt -w .', 'vxfmt migrate'],
    },
    guide: 'Ler o guia',
    bench: 'Benchmarks',
  },
  family: {
    lines: ['Também da versatile.sh.', 'Em prévia.'],
    lead: 'Ferramentas públicas que ainda não têm versão lançada. As flags e a saída podem mudar, e nenhuma tem benchmark publicado.',
    more: 'Mais da versatile.sh',
    items: [
      { id: 'vxtest', name: 'vxtest', what: 'Roda go test só nos pacotes que uma mudança pode afetar', href: '/docs/guide/test-runner', preview: true },
      { id: 'vtc', name: 'vtc', what: 'Orquestrador de testes', href: 'https://github.com/versatile-sh/vtc', preview: true },
      { id: 'shinsoku', name: 'shinsoku', what: 'Executor de tarefas', href: 'https://github.com/versatile-sh/shinsoku', preview: true },
      { id: 'versatile', name: 'versatile.sh', what: 'O time e tudo o que ele constrói', href: 'https://versatile.sh', preview: false },
    ],
  },
  preview: 'As flags, a configuração e a saída podem mudar entre versões, e ele não tem benchmark publicado.',
};

/** The strings of a language without the hidden tools (src/visibility.ts): the menu keeps a tool in preview, and questions about a hidden tool are left out. */
function shown(strings: Strings): Strings {
  return {
    ...strings,
    tools: strings.tools.filter((tool) => isToolListed(tool.id)),
    faq: { ...strings.faq, items: strings.faq.items.filter((item) => !item.tool || isToolShown(item.tool)) },
  };
}

export const ui: Record<Lang, Strings> = { en: shown(en), 'pt-br': shown(ptBr) };

export function pick<T>(table: Record<Lang, T>, lang: Lang): T {
  return table[lang];
}
