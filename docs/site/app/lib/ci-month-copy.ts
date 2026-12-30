import type { Lang } from './i18n';

/** Where the measurement of one CI line stands. */
export type Status = 'measured' | 'pending' | 'blocked' | 'no-scenario';
const en = {
  metric: 'October 2026',
  platform: 'CI platform',
  jobMinutes: 'Job minutes (all workflows)',
  billed: 'Billed minutes (each job rounded up)',
  usd: 'USD if the repository were private',
  prRuns: 'PR runs · push/post-merge runs',
  rerun: 'Re-run minutes · retests',
  wall: 'PR wall time to green, median · p90 (min)',
  critical: 'Critical path of green PRs',
  category: 'Category',
  minutes: 'Minutes',
  share: 'Share',
  line: 'Line',
  real: 'Real minutes (share)',
  runs: 'Executions',
  ceiling: 'Ceiling, USD if private',
  saved: 'Saved with vxc',
  savedCols: ['Minutes', 'Dev-wait hours', 'CPU-hours', 'GB-hours', 'USD', 'kWh'],
  none: 're-measuring',
  project: 'Project',
  total: 'Measured lines only',
  status: { measured: 'measured', pending: 're-measuring', blocked: 'blocked: coverage', 'no-scenario': 'no scenario' } as Record<Status, string>,
};

/** The words of the OSS CI month tables. */
export const copy: Record<Lang, typeof en> = {
  en,
  'pt-br': {
    metric: 'Outubro de 2026',
    platform: 'Plataforma de CI',
    jobMinutes: 'Minutos de job (todos os workflows)',
    billed: 'Minutos cobrados (cada job arredondado para cima)',
    usd: 'USD se o repositório fosse privado',
    prRuns: 'Execuções de PR · de push/pós-merge',
    rerun: 'Minutos de reexecução · retests',
    wall: 'Tempo até o PR ficar verde, mediana · p90 (min)',
    critical: 'Caminho crítico dos PRs verdes',
    category: 'Categoria',
    minutes: 'Minutos',
    share: 'Fatia',
    line: 'Linha',
    real: 'Minutos reais (fatia)',
    runs: 'Execuções',
    ceiling: 'Teto, USD se privado',
    saved: 'Poupado com o vxc',
    savedCols: ['Minutos', 'Horas de espera', 'Horas de CPU', 'GB·h', 'USD', 'kWh'],
    none: 'remedindo',
    project: 'Projeto',
    total: 'Só linhas medidas',
    status: { measured: 'medido', pending: 'remedindo', blocked: 'bloqueado: cobertura', 'no-scenario': 'sem cenário' },
  },
};

/** The names of the CI step categories. */
export const categories: Record<Lang, Record<string, string>> = {
  en: {
    test: 'Tests in their own step (go test, mage test, 386, Windows)',
    'unit-bundle': 'Unit-test bundle (make / mage check: style, vet, go test -race)',
    lint: 'Lint (golangci-lint, staticcheck, go vet, govulncheck)',
    fmt: 'Format check',
    setup: 'Setup and teardown (checkout, toolchains, caches)',
    other: 'Other CI steps (build, generate, diff)',
    'other workflows': 'Other workflows (images, CodeQL, bots)',
    'unit test': 'Unit tests (amd64, arm64, 386)',
    'lint+fmt bundle (make verify + make fix)': 'Lint and format bundle (make verify + make fix)',
    build: 'Build',
    'other tests (e2e, integration, robustness, fuzz, coverage)': 'Other tests (e2e, integration, robustness, fuzz, coverage)',
  },
  'pt-br': {
    test: 'Testes em step próprio (go test, mage test, 386, Windows)',
    'unit-bundle': 'Pacote de teste unitário (make / mage check: estilo, vet, go test -race)',
    lint: 'Lint (golangci-lint, staticcheck, go vet, govulncheck)',
    fmt: 'Checagem de formatação',
    setup: 'Preparação e encerramento (checkout, toolchains, caches)',
    other: 'Outros steps de CI (build, generate, diff)',
    'other workflows': 'Outros workflows (imagens, CodeQL, bots)',
    'unit test': 'Testes unitários (amd64, arm64, 386)',
    'lint+fmt bundle (make verify + make fix)': 'Pacote de lint e formatação (make verify + make fix)',
    build: 'Build',
    'other tests (e2e, integration, robustness, fuzz, coverage)': 'Outros testes (e2e, integração, robustez, fuzz, cobertura)',
  },
};
