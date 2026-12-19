import type { CaseInfo } from './grid-model.ts';

const rules: CaseInfo['example'] = [
  { code: 'func init() { register() }', rule: 'no-init' },
  { code: 'fmt.Println("debug")', rule: 'forbid-call' },
  { code: 'import "github.com/stretchr/testify/mock"', rule: 'deny-import' },
];

const peer: CaseInfo['peer'] = {
  en: 'golangci-lint 2.15.0 is the incumbent Go lint runner, the tool vxlint is meant to replace in a pipeline, so the comparison is against what a team runs today. It is set to run only gochecknoinits, forbidigo and depguard, the three linters that implement these rules. It type-checks every package to answer, although these rules read only syntax.',
  'pt-br': 'O golangci-lint 2.15.0 é o runner de lint de Go já estabelecido, a ferramenta que o vxlint quer substituir numa pipeline, então a comparação é com o que um time roda hoje. Ele roda só gochecknoinits, forbidigo e depguard, os três linters que implementam essas regras. Ele faz type-check de todos os pacotes para responder, embora essas regras leiam só a sintaxe.',
};

const identical: CaseInfo['identical'] = {
  en: 'Rules: no-init, forbid-call and deny-import against gochecknoinits, forbidigo and depguard. Config: the same settings and exclusions on both sides (golangci-equal.yml). Findings: compared line by line before any timing, and only an identical pair gets a ratio.',
  'pt-br': 'Regras: no-init, forbid-call e deny-import contra gochecknoinits, forbidigo e depguard. Configuração: as mesmas definições e exclusões nos dois lados (golangci-equal.yml). Achados: comparados linha a linha antes de qualquer medição, e só um par idêntico recebe razão.',
};

const finds: CaseInfo['finds'] = {
  en: 'Three architecture rules: no init functions; no fmt.Print calls and no context.Background or context.TODO outside the entry points (cmd, app, main.go); no mock library imports in test files and no second logger beside log/slog.',
  'pt-br': 'Três regras de arquitetura: nenhuma função init; nenhuma chamada fmt.Print e nenhum context.Background ou context.TODO fora dos pontos de entrada (cmd, app, main.go); nenhum import de biblioteca de mock em arquivos de teste e nenhum segundo logger além do log/slog.',
};

/** The explanation cards the page shows until the benchmark data carries its own: one per case id, in both languages. */
export const caseRegistry: Record<string, CaseInfo> = {
  'case-1': {
    title: { en: 'Forbidden patterns on a whole repository', 'pt-br': 'Padrões proibidos em um repositório inteiro' },
    about: { en: 'One lint of the whole repository with three rules, warm and cold, as a CI job runs it on every pull request.', 'pt-br': 'Um lint do repositório inteiro com três regras, quente e frio, como um job de CI roda em cada pull request.' },
    finds,
    example: rules,
    peer,
    identical,
  },
  'inner-loop': {
    title: { en: 'Developer inner loop: lint after an edit', 'pt-br': 'Ciclo interno do desenvolvedor: lint depois de uma edição' },
    about: { en: 'The files of a real merged pull request are edited again before every run, then both tools lint the edited directories, as a save hook does.', 'pt-br': 'Os arquivos de um pull request real já integrado são editados de novo antes de cada execução, e as duas ferramentas fazem lint dos diretórios editados, como um hook de salvar faz.' },
    finds,
    example: rules,
    peer,
    identical,
  },
  'pr-ci': {
    title: { en: 'Pull-request CI: the whole module per merged PR', 'pt-br': 'CI de pull request: o módulo inteiro por PR integrado' },
    about: { en: 'Eight real merged commits are checked out one at a time and the whole module is linted, once on a fresh runner with every cache empty and once with caches restored from main.', 'pt-br': 'Oito commits reais já integrados são extraídos um a um e o módulo inteiro passa por lint, uma vez num runner novo com todos os caches vazios e outra com os caches restaurados da main.' },
    finds,
    example: rules,
    peer,
    identical,
  },
  'full-run': {
    title: { en: 'Monorepo full run', 'pt-br': 'Execução completa do monorepo' },
    about: { en: 'The whole kubernetes module linted once, with the build cache warm and with every cache empty: the nightly and the scheduled run.', 'pt-br': 'O módulo inteiro do kubernetes passa por lint uma vez, com o cache de build quente e com todos os caches vazios: a execução noturna e a agendada.' },
    finds,
    example: rules,
    peer,
    identical,
  },
};
