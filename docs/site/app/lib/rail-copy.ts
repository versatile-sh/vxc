import type { Lang } from './i18n';

/** The things the rail section can show: the tools that ship, then the internal layers under them. */
export type RailId = 'vxlint' | 'vxfmt' | 'vxtest' | 'loader' | 'parser' | 'kit';

/** One line of a sample block: a command with its prompt, a line of output, a line of the summary on standard error, or a name with its role. */
export type SampleLine = { kind: 'cmd' | 'out' | 'err'; text: string } | { kind: 'row'; name: string; text: string };

/** The block shown for one item: lines copied from the quickstart, CLI and architecture pages of the guides, never composed; where a guide prints no output for a tool, the block is its command snippet. */
export type Sample = readonly SampleLine[];

/** Everything the rail section says, apart from the tools' own names and descriptions, which come from the site's tool list. */
export type RailCopy = {
  lines: [string, string];
  lead: string;
  label: string;
  layers: Record<'loader' | 'parser' | 'kit', string>;
  samples: Record<RailId, Sample>;
};

const lintBlock: Sample = [
  { kind: 'cmd', text: 'vxlint .' },
  { kind: 'out', text: 'internal/quiet/quiet.go:35:11: time.Now: read time through the injected clock port' },
  { kind: 'out', text: 'internal/store/store.go:23:37: time.Now: read time through the injected clock port' },
  { kind: 'out', text: 'internal/store/store.go:28:12: os.Getenv: read configuration once in the composition root' },
  { kind: 'out', text: 'internal/store/store.go:31:6: exported Save has no doc comment' },
  { kind: 'err', text: 'files=5 excluded=1 bytes=1489 findings=4 errors=0 warnings=0 cached=0' },
];

const formatBlock: Sample = [
  { kind: 'cmd', text: 'vxfmt -l .     # list the files that would change' },
  { kind: 'cmd', text: 'vxfmt -d .     # show the changes as a diff' },
  { kind: 'cmd', text: 'vxfmt -w .     # write them' },
  { kind: 'cmd', text: 'vxfmt -stats . # how many files the cache answered, and how many changed' },
];

const testBlock: Sample = [
  { kind: 'cmd', text: 'vxtest' },
  { kind: 'cmd', text: 'vxtest -- -race -count=1          # flags after -- go to go test unchanged' },
  { kind: 'cmd', text: 'vxtest --since HEAD~1             # compare with a revision instead of a merge base' },
  { kind: 'cmd', text: 'vxtest --base origin/develop      # another base branch' },
];

const loaderBlock: Sample = [
  { kind: 'out', text: 'load.Load(cfg, "./...")' },
  { kind: 'row', name: '  modules', text: 'go.work or go.mod' },
  { kind: 'row', name: '  match', text: 'directory patterns walk the tree' },
  { kind: 'row', name: '  checks', text: 'internal/ visibility, import cycles' },
  { kind: 'row', name: '  tests', text: '"p [p.test]", "p_test [p.test]", "p.test"' },
];

const parserBlock: Sample = [
  { kind: 'row', name: 'parser/scan', text: 'tokens as flat arrays (kind, start, end), line directives' },
  { kind: 'row', name: 'parser/syntax', text: 'bracket matching and comment groups in one pass over the tokens' },
  { kind: 'row', name: 'parser/ast', text: 'the node store' },
  { kind: 'row', name: 'parser/goast', text: 'Convert: the go/ast tree go/parser builds' },
];

const en: RailCopy = {
  lines: ['Pick a tool.', 'See what it does.'],
  lead: 'Every command and every sample line below is copied from the guides. Under the tools sit the internal layers they share.',
  label: 'Tools and layers',
  layers: {
    loader: 'Lists the packages a pattern matches and what they import, without the go command.',
    parser: "vxc's own Go parser, inside the tools: the whole grammar, bodies read only on demand.",
    kit: 'The base every tool shares: findings, caches, the worker pool, configuration and output.',
  },
  samples: {
    vxlint: lintBlock,
    vxfmt: formatBlock,
    vxtest: testBlock,
    loader: loaderBlock,
    parser: parserBlock,
    kit: [
      { kind: 'row', name: 'kit/port/', text: 'Contract: Finding, File, Report, SyntaxRule, Clock' },
      { kind: 'row', name: 'kit/engine/', text: 'Worker pool, finding order and the once-per-package rule' },
      { kind: 'row', name: 'kit/config/', text: 'Configuration file parsing' },
      { kind: 'row', name: 'kit/output/', text: 'Pure: text, JSON, SARIF 2.1.0 and GitHub annotation output' },
    ],
  },
};

const ptBr: RailCopy = {
  lines: ['Escolha uma ferramenta.', 'Veja o que ela faz.'],
  lead: 'Cada comando e cada linha de exemplo abaixo vem dos guias. Sob as ferramentas ficam as camadas internas que elas compartilham.',
  label: 'Ferramentas e camadas',
  layers: {
    loader: 'Lista os pacotes que um padrão casa e o que eles importam, sem o comando go.',
    parser: 'O parser de Go próprio do vxc, dentro das ferramentas: a gramática inteira, corpos lidos só sob demanda.',
    kit: 'A base que toda ferramenta compartilha: achados, caches, o pool de workers, configuração e saída.',
  },
  samples: {
    vxlint: lintBlock,
    vxfmt: formatBlock,
    vxtest: testBlock,
    loader: loaderBlock,
    parser: parserBlock,
    kit: [
      { kind: 'row', name: 'kit/port/', text: 'Contrato: Finding, File, Report, SyntaxRule, Clock' },
      { kind: 'row', name: 'kit/engine/', text: 'Pool de workers, ordem dos achados e a regra de uma vez por pacote' },
      { kind: 'row', name: 'kit/config/', text: 'Parse do arquivo de configuração' },
      { kind: 'row', name: 'kit/output/', text: 'Puro: saída em texto, JSON, SARIF 2.1.0 e anotações do GitHub' },
    ],
  },
};

/** The rail section's copy in each language. */
export const railCopy: Record<Lang, RailCopy> = { en, 'pt-br': ptBr };
