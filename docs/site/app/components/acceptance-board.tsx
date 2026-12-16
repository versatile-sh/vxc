import { createContext, use, type CSSProperties } from 'react';
import { Link } from '@/components/site-link';
import { aheadOnAll, fastest, metrics, phases, type Acceptance, type Metric, type NotTimed, type ParityPath, type Phase, type Row, type Spread, type Verdict } from '@/lib/acceptance-model';
import { prefix, type Lang } from '@/lib/i18n';
import { repoUrl } from '@/lib/shared';
import { sortBy, type Direction, type SortState, type SortValue } from '@/lib/sort';
import { useSort } from '@/lib/use-sort';
import { SortHead, SortStatus } from './sort-head';

type Copy = {
  caption: string;
  phase: Record<Phase, { name: string; what: string }>;
  metric: Record<Metric, string>;
  verdict: Record<Metric, Record<Verdict, string>>;
  median: string;
  range: string;
  beyond: string;
  repos: string;
  top: (shown: string, total: string) => string;
  seeAll: (total: string, without: string) => string;
  tip: Record<BoardKey, (waves: string, band: string | null) => string>;
  repo: string;
  goFiles: string;
  peerCold: string;
  oursCold: string;
  ratio: Record<Phase, string>;
  memCold: string;
  sorted: (column: string, dir: Direction) => string;
  unjudged: (newer: string, band: string) => string;
  bands: string;
  noJudgments: string;
  legend: string;
  notTimed: (n: string, total: string) => string;
  reason: Record<NotTimed['reason'], string>;
  facts: { run: string; data: string; runner: (vcpus: string, cpus: string) => string; runs: (n: string) => string; method: string; commit: string };
  parity: { caption: string; path: Record<ParityPath['path'], { name: string; what: string }>; identical: string; known: string; different: string; failed: string; data: string; count: (n: string, excluded: string) => string; again: string };
};

const copy: Record<Lang, Copy> = {
  en: {
    caption: 'golangci-lint over vxlint, median of the comparable repositories; above 1× vxlint used less',
    phase: {
      cold: { name: 'Empty caches', what: 'a fresh CI runner' },
      edit: { name: 'After a one-file edit', what: 'the next run, caches warm' },
      noop: { name: 'Unchanged rerun', what: 'everything from cache' },
    },
    metric: { wall: 'Wall time', cpu: 'CPU time', mem: 'Peak memory' },
    verdict: {
      wall: { faster: 'faster', tie: 'within noise', slower: 'slower', unassessed: 'not judged' },
      cpu: { faster: 'less CPU', tie: 'within noise', slower: 'more CPU', unassessed: 'not judged' },
      mem: { faster: 'less memory', tie: 'within noise', slower: 'more memory', unassessed: 'not judged' },
    },
    median: 'median',
    range: 'lowest to highest',
    beyond: 'beyond noise',
    repos: 'Every comparable repository, largest first',
    top: (shown, total) => `The ${shown} fastest of ${total} measured repositories`,
    seeAll: (total, without) => `See all ${total} (and the ${without} without a ratio)`,
    tip: {
      repo: () => 'The public repository, at the commit that was measured. Its name opens it on GitHub.',
      goFiles: () => 'Go files in the repository at that commit.',
      peerCold: (waves) => `golangci-lint on a fresh runner with empty caches: wall time in seconds, median of ${waves} runs of the same job.`,
      oursCold: (waves) => `vxlint in the same job, on the same runner, with empty caches: wall time in seconds, median of ${waves} runs.`,
      cold: (_, band) => band === null ? `How many times faster vxlint was than golangci-lint with empty caches (wall time). No noise band was available for this comparison.` : `How many times faster vxlint was than golangci-lint with empty caches (wall time). In the accent: ahead beyond the ${band} noise band. Gray: inside the band.`,
      edit: (_, band) => band === null ? `The same ratio after a one-file edit, with caches warm. No noise band was available for this comparison.` : `The same ratio after a one-file edit, with caches warm. In the accent: ahead beyond the ${band} noise band. Gray: inside it.`,
      noop: (_, band) => band === null ? `The same ratio on an unchanged rerun, everything from cache. No noise band was available for this comparison.` : `The same ratio on an unchanged rerun, everything from cache. In the accent: ahead beyond the ${band} noise band. Gray: inside it.`,
      mem: (_, band) => band === null ? `Peak memory of golangci-lint over vxlint with empty caches. No noise band was available for this comparison.` : `Peak memory of golangci-lint over vxlint with empty caches. In the accent: vxlint used less beyond the ${band} noise band. Amber: it used more. Gray: inside the band.`,
    },
    repo: 'Repository',
    goFiles: 'Go files',
    peerCold: 'golangci-lint, empty caches',
    oursCold: 'vxlint, empty caches',
    ratio: { cold: '× empty', edit: '× edit', noop: '× rerun' },
    memCold: '× memory',
    sorted: (column, dir) => `Sorted by ${column}, ${dir === 'asc' ? 'ascending' : 'descending'}`,
    unjudged: (newer, band) => `Not judged: the repositories that ran on Go ${newer}, because the run measured its noise band (the same tool twice in one job) only on Go ${band}. Their ratios are in the table as measured.`,
    noJudgments: 'No Go version was assessed against a noise band. The table shows the measured ratios.',
    bands: 'Noise band, wall / CPU / memory',
    legend: 'In the table, a ratio in the accent has vxlint ahead beyond the noise band, an amber one has it behind beyond the band, a gray one is inside the band, and an uncoloured one was not judged.',
    notTimed: (n, total) => `${n} of ${total} repositories carry no ratio, because the two tools did not do the same work there or were not timed:`,
    reason: {
      typecheck: 'golangci-lint reported a type-check error on the runner',
      'v1-config': 'a version 1 config: the benchmark times one only after a separate same-work check of its migration, which these do not have',
      'tool-failed': 'golangci-lint itself fails on the tree, and so does vxc',
      diagnostics: 'the two tools report different diagnostics',
      known: 'the findings match only through a documented difference',
      missing: 'no run recorded',
    },
    facts: {
      run: 'CI run',
      data: 'every number of the run',
      runner: (vcpus, cpus) => `GitHub-hosted runners, ${vcpus} vCPU on ${cpus} CPU models, both tools in the same job`,
      runs: (n) => `${n} runs per side, median of the same-job ratios`,
      method: 'How it is measured',
      commit: 'vxc',
    },
    parity: {
      caption: 'Same findings first: the parity run of the same release, before any timing',
      path: {
        'vxc-readthrough': { name: 'vxlint', what: "reading the repository's .golangci.yml" },
        'vxc-migrate': { name: 'vxc migrate, vxlint, vxfmt', what: 'after moving the config to vxc.yml; findings and formatted files' },
      },
      identical: 'identical',
      known: 'documented difference',
      different: 'different',
      failed: 'failed',
      data: 'parity data',
      count: (n, excluded) => `${n} repositories, ${excluded} more left out and listed with the reason`,
      again: 'Run one again',
    },
  },
  'pt-br': {
    caption: 'golangci-lint sobre vxlint, mediana dos repositórios comparáveis; acima de 1× o vxlint gastou menos',
    phase: {
      cold: { name: 'Caches vazios', what: 'um runner de CI novo' },
      edit: { name: 'Depois de editar um arquivo', what: 'a execução seguinte, caches quentes' },
      noop: { name: 'Nova execução sem mudança', what: 'tudo do cache' },
    },
    metric: { wall: 'Tempo de parede', cpu: 'Tempo de CPU', mem: 'Pico de memória' },
    verdict: {
      wall: { faster: 'mais rápido', tie: 'dentro do ruído', slower: 'mais lento', unassessed: 'não avaliado' },
      cpu: { faster: 'menos CPU', tie: 'dentro do ruído', slower: 'mais CPU', unassessed: 'não avaliado' },
      mem: { faster: 'menos memória', tie: 'dentro do ruído', slower: 'mais memória', unassessed: 'não avaliado' },
    },
    median: 'mediana',
    range: 'do menor ao maior',
    beyond: 'além do ruído',
    repos: 'Todos os repositórios comparáveis, o maior primeiro',
    top: (shown, total) => `Os ${shown} mais rápidos de ${total} repositórios medidos`,
    seeAll: (total, without) => `Ver os ${total} (e os ${without} sem razão)`,
    tip: {
      repo: () => 'O repositório público, no commit que foi medido. O nome abre o repositório no GitHub.',
      goFiles: () => 'Arquivos Go do repositório nesse commit.',
      peerCold: (waves) => `golangci-lint num runner novo com caches vazios: tempo de parede em segundos, mediana de ${waves} execuções do mesmo job.`,
      oursCold: (waves) => `vxlint no mesmo job, no mesmo runner, com caches vazios: tempo de parede em segundos, mediana de ${waves} execuções.`,
      cold: (_, band) => band === null ? `Quantas vezes o vxlint foi mais rápido que o golangci-lint com caches vazios (tempo de parede). Não havia faixa de ruído disponível para esta comparação.` : `Quantas vezes o vxlint foi mais rápido que o golangci-lint com caches vazios (tempo de parede). Na cor de destaque: à frente além da faixa de ruído de ${band}. Cinza: dentro da faixa.`,
      edit: (_, band) => band === null ? `A mesma razão depois de editar um arquivo, com caches quentes. Não havia faixa de ruído disponível para esta comparação.` : `A mesma razão depois de editar um arquivo, com caches quentes. Na cor de destaque: à frente além da faixa de ruído de ${band}. Cinza: dentro dela.`,
      noop: (_, band) => band === null ? `A mesma razão numa nova execução sem mudança, tudo do cache. Não havia faixa de ruído disponível para esta comparação.` : `A mesma razão numa nova execução sem mudança, tudo do cache. Na cor de destaque: à frente além da faixa de ruído de ${band}. Cinza: dentro dela.`,
      mem: (_, band) => band === null ? `Pico de memória do golangci-lint sobre o do vxlint com caches vazios. Não havia faixa de ruído disponível para esta comparação.` : `Pico de memória do golangci-lint sobre o do vxlint com caches vazios. Na cor de destaque: o vxlint usou menos além da faixa de ruído de ${band}. Âmbar: usou mais. Cinza: dentro da faixa.`,
    },
    repo: 'Repositório',
    goFiles: 'Arquivos Go',
    peerCold: 'golangci-lint, caches vazios',
    oursCold: 'vxlint, caches vazios',
    ratio: { cold: '× vazio', edit: '× edição', noop: '× nova' },
    memCold: '× memória',
    sorted: (column, dir) => `Ordenado por ${column}, ${dir === 'asc' ? 'crescente' : 'decrescente'}`,
    unjudged: (newer, band) => `Não avaliado: os repositórios que rodaram no Go ${newer}, porque a execução mediu a faixa de ruído (a mesma ferramenta duas vezes no mesmo job) só no Go ${band}. As razões deles estão na tabela como foram medidas.`,
    noJudgments: 'Nenhuma versão do Go foi avaliada com base em uma faixa de ruído. A tabela mostra as razões medidas.',
    bands: 'Faixa de ruído, parede / CPU / memória',
    legend: 'Na tabela, uma razão na cor de destaque tem o vxlint à frente além da faixa de ruído, uma âmbar o tem atrás além da faixa, uma cinza fica dentro da faixa, e uma sem cor não foi avaliada.',
    notTimed: (n, total) => `${n} de ${total} repositórios não têm razão, porque as duas ferramentas não fizeram o mesmo trabalho ali ou não foram cronometradas:`,
    reason: {
      typecheck: 'o golangci-lint apontou um erro de checagem de tipos no runner',
      'v1-config': 'uma config da versão 1: o benchmark só cronometra uma depois de uma checagem separada de mesmo trabalho da migração, que estas não têm',
      'tool-failed': 'o próprio golangci-lint falha na árvore, e o vxc também',
      diagnostics: 'as duas ferramentas apontam diagnósticos diferentes',
      known: 'os achados só batem por meio de uma diferença documentada',
      missing: 'nenhuma execução registrada',
    },
    facts: {
      run: 'execução de CI',
      data: 'todos os números da execução',
      runner: (vcpus, cpus) => `runners hospedados do GitHub, ${vcpus} vCPU em ${cpus} modelos de CPU, as duas ferramentas no mesmo job`,
      runs: (n) => `${n} execuções por lado, mediana das razões do mesmo job`,
      method: 'Como é medido',
      commit: 'vxc',
    },
    parity: {
      caption: 'Mesmos achados primeiro: a execução de paridade da mesma versão, antes de qualquer cronômetro',
      path: {
        'vxc-readthrough': { name: 'vxlint', what: 'lendo o .golangci.yml do repositório' },
        'vxc-migrate': { name: 'vxc migrate, vxlint, vxfmt', what: 'depois de mover a config para o vxc.yml; achados e arquivos formatados' },
      },
      identical: 'idênticos',
      known: 'diferença documentada',
      different: 'diferentes',
      failed: 'falhou',
      data: 'dados de paridade',
      count: (n, excluded) => `${n} repositórios, mais ${excluded} deixados de fora e listados com o motivo`,
      again: 'Rode um de novo',
    },
  },
};

const nf = (lang: Lang, digits: number) => new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { minimumFractionDigits: digits, maximumFractionDigits: digits });

const times = (lang: Lang, x: number) => `${nf(lang, x >= 10 ? 0 : x >= 1.995 ? 1 : 2).format(x)}×`;

const secs = (lang: Lang, s: number) => `${nf(lang, s < 10 ? 2 : s < 100 ? 1 : 0).format(s)} s`;

const order: Verdict[] = ['faster', 'tie', 'slower', 'unassessed'];

type BoardKey = 'repo' | 'goFiles' | 'peerCold' | 'oursCold' | Phase | 'mem';

const boardKeys: readonly BoardKey[] = ['repo', 'goFiles', 'peerCold', 'oursCold', ...phases, 'mem'];

const firstDirection: Record<BoardKey, Direction> = { repo: 'asc', goFiles: 'desc', peerCold: 'asc', oursCold: 'asc', cold: 'desc', edit: 'desc', noop: 'desc', mem: 'desc' };

const defaultSort: Record<'top' | 'all', SortState<BoardKey>> = { top: { key: 'cold', dir: 'desc' }, all: { key: 'goFiles', dir: 'desc' } };

const TOP = 33;

/** What the board shows: the fastest repositories on the landing page, every comparable one with the notes of the run on the benchmarks page. */
export type BoardView = 'top' | 'all';

function valueOf(r: Row, key: BoardKey): SortValue {
  switch (key) {
    case 'repo': return r.repo;
    case 'goFiles': return r.goFiles;
    case 'peerCold': return r.cells.cold.wall.peer;
    case 'oursCold': return r.cells.cold.wall.ours;
    case 'cold':
    case 'edit':
    case 'noop': return r.cells[key].wall.ratio;
    case 'mem': return r.cells.cold.mem.ratio;
  }
}

function SpreadCell({ s, metric, lang }: { s: Spread; metric: Metric; lang: Lang }) {
  const t = copy[lang];
  const total = order.reduce((n, v) => n + s.count[v], 0);
  const words = aheadOnAll(s) && s.count.unassessed === 0
    ? [`${total} ${t.verdict[metric].faster}`, `${s.count.faster} ${t.beyond}`]
    : order.filter((v) => s.count[v] > 0).map((v) => `${s.count[v]} ${t.verdict[metric][v]}`);
  return (
    <td data-ahead={aheadOnAll(s) || undefined} data-label={t.metric[metric]}>
      <span className="acc-median">{times(lang, s.median)}</span>
      <span className="acc-range" title={t.range}>
        {times(lang, s.min)} – {times(lang, s.max)}
      </span>
      <span className="acc-bar" aria-hidden="true">
        {order.map((v) => (s.count[v] ? <span key={v} data-v={v} style={{ '--n': s.count[v] / total } as CSSProperties} /> : null))}
      </span>
      <span className="acc-counts">{words.join(' · ')}</span>
    </td>
  );
}

function Ratio({ cell, lang }: { cell: { ratio: number; verdict: Verdict }; lang: Lang }) {
  return (
    <td className="acc-num" data-v={cell.verdict}>
      {times(lang, cell.ratio)}
    </td>
  );
}

/** The 100-repository run of vxlint against golangci-lint: the median ratio of each phase and metric over every comparable repository, then the table. In the `top` view the table lists the 33 fastest with a link to the full page; in the `all` view it lists every comparable repository, and the noise bands, what was not judged, the repositories with no ratio and why follow it. */
export function AcceptanceBoard({ data, lang, method, view = 'top' }: { data: Acceptance; lang: Lang; method: string; view?: BoardView }) {
  const t = copy[lang];
  const judged = data.toolchains.judged.length > 0 && phases.some((p) => metrics.some((m) => data.bands[p][m] != null));
  const band = (p: Phase, m: Metric) => {
    const value = data.bands[p][m];
    return judged && value != null ? `±${nf(lang, 0).format(value * 100)}%` : null;
  };
  const cpus = data.run.cpus.length;
  const { sort, touched, onSort } = useSort(defaultSort[view], firstDirection);
  const waves = String(data.run.waves);
  const bandOf: Record<BoardKey, string | null> = { repo: '', goFiles: '', peerCold: '', oursCold: '', cold: band('cold', 'wall'), edit: band('edit', 'wall'), noop: band('noop', 'wall'), mem: band('cold', 'mem') };
  const full = view === 'all';
  const shown = full ? data.rows : fastest(data.rows, TOP);
  const caption = full ? t.repos : t.top(String(shown.length), String(data.comparable));
  const names: Record<BoardKey, string> = { repo: t.repo, goFiles: t.goFiles, peerCold: t.peerCold, oursCold: t.oursCold, cold: t.ratio.cold, edit: t.ratio.edit, noop: t.ratio.noop, mem: t.memCold };
  const rows = sortBy(shown, sort, valueOf);
  return (
    <div className="acc" id={full ? 'acceptance-board' : undefined} data-vxc-data={full ? '' : undefined}>
      <div className="acc-frame bubble">
        <table className="acc-summary">
          <caption>{t.caption}</caption>
          <thead>
            <tr>
              <td />
              {metrics.map((m) => (
                <th key={m} scope="col">
                  {t.metric[m]}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {phases.map((p) => (
              <tr key={p}>
                <th scope="row">
                  <span className="acc-phase">{t.phase[p].name}</span>
                  <span className="acc-what">{t.phase[p].what}</span>
                </th>
                {metrics.map((m) => (
                  <SpreadCell key={m} s={data.spread[p][m]} metric={m} lang={lang} />
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {full ? (
        <p className="acc-note">
          {judged ? (
            <>
              {data.toolchains.unjudged.length ? `${t.unjudged(data.toolchains.unjudged.join(', '), data.toolchains.judged.join(', '))} ` : null}
              {t.bands}: {phases.map((p) => `${t.phase[p].name} ${metrics.map((m) => band(p, m) ?? '—').join(' / ')}`).join(' · ')}. {t.legend}
            </>
          ) : t.noJudgments}
        </p>
      ) : (
        <p className="acc-top">
          <span>{caption}</span>
          <Link to={`${prefix(lang)}/docs/guide/benchmarks#acceptance-board`}>{t.seeAll(String(data.comparable), String(data.total - data.comparable))}</Link>
        </p>
      )}

      <div className="acc-scroll bubble" tabIndex={0} role="region" aria-label={caption}>
        <table className="acc-table">
          <caption className="sr-only">{caption}</caption>
          <thead>
            <tr>
              {boardKeys.map((k) => (
                <SortHead key={k} k={k} sort={sort} onSort={onSort} label={names[k]} tip={t.tip[k](waves, bandOf[k])} cell={k === 'repo' ? undefined : { className: 'acc-num' }} />
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.repo}>
                <th scope="row">
                  <a href={`https://github.com/${r.repo}/tree/${r.commit}`} target="_blank" rel="noopener noreferrer">
                    {r.repo}
                  </a>
                </th>
                <td className="acc-num">{nf(lang, 0).format(r.goFiles)}</td>
                <td className="acc-num">{secs(lang, r.cells.cold.wall.peer)}</td>
                <td className="acc-num">{secs(lang, r.cells.cold.wall.ours)}</td>
                {phases.map((p) => (
                  <Ratio key={p} cell={r.cells[p].wall} lang={lang} />
                ))}
                <Ratio cell={r.cells.cold.mem} lang={lang} />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <SortStatus text={touched ? t.sorted(names[sort.key], sort.dir) : ''} />

      {full ? (
        <details className="acc-out">
          <summary>{t.notTimed(String(data.total - data.comparable), String(data.total))}</summary>
          <ul>
            {data.notTimed.map((g) => (
              <li key={g.reason}>
                <strong>
                  {g.repos.length} · {t.reason[g.reason]}
                </strong>
                <span>{g.repos.join(', ')}</span>
              </li>
            ))}
          </ul>
        </details>
      ) : null}

      <p className="acc-facts">
        <span>
          <a href={`${repoUrl}/blob/main/${data.run.data}`}>{t.facts.run}</a> <code>{data.run.id}</code> · {data.run.date}
        </span>
        <span>
          {t.facts.commit} <code>{data.run.vxc.slice(0, 9)}</code> · golangci-lint {data.run.peer} · Go {data.run.go}
        </span>
        <span>{t.facts.runner(String(data.run.vcpus), String(cpus))}</span>
        <span>{t.facts.runs(String(data.run.waves))}</span>
        <Link to={method}>{t.facts.method}</Link>
      </p>
    </div>
  );
}

/** The parity headline of the acceptance run: per vxc path, how many repositories gave identical findings, matched through a documented difference, differed or failed. */
export function AcceptanceParity({ data, lang }: { data: Acceptance; lang: Lang }) {
  const t = copy[lang].parity;
  return (
    <div className="parity-frame acc-parity bubble">
      <table className="parity-table">
        <caption>{t.caption}</caption>
        <thead>
          <tr>
            <td />
            <th scope="col" className="acc-num">
              {t.identical}
            </th>
            <th scope="col" className="acc-num">
              {t.known}
            </th>
            <th scope="col" className="acc-num">
              {t.different}
            </th>
            <th scope="col" className="acc-num">
              {t.failed}
            </th>
          </tr>
        </thead>
        <tbody>
          {data.parity.paths.map((p) => (
            <tr key={p.path}>
              <th scope="row">
                {t.path[p.path].name}
                <span className="parity-version">{t.path[p.path].what}</span>
              </th>
              <td className="acc-num" data-v="faster">
                {p.identical}
              </td>
              <td className="acc-num">{p.known}</td>
              <td className="acc-num">{p.different}</td>
              <td className="acc-num">{p.failed}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="acc-facts">
        <span>
          <a href={`${repoUrl}/blob/main/${data.parity.data}`}>{t.data}</a> <code>{data.parity.run}</code>
        </span>
        <span>{t.count(String(data.parity.repos), String(data.parity.excluded))}</span>
        <span>
          {t.again} <code>mise run accept:one -- prometheus/prometheus</code>
        </span>
      </p>
    </div>
  );
}

/** The acceptance run a docs page was built with, when its source includes AcceptanceRun. */
export const AcceptanceContext = createContext<{ data: Acceptance; lang: Lang } | null>(null);

/** The 100-repository board inside a docs page, from the run its loader read. */
export function AcceptanceRun() {
  const ctx = use(AcceptanceContext);
  if (!ctx) return null;
  return <AcceptanceBoard view="all" data={ctx.data} lang={ctx.lang} method={`${prefix(ctx.lang)}/docs/learn/benchmark-methodology#the-100-repository-run-what-it-covers`} />;
}
