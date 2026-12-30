import { memo, useState } from 'react';
import { Badge } from '@/kit';
import { Segmented } from '@/kit/segmented';
import { copy, times, type ViewKey } from '@/lib/acceptance-copy';
import { phases, type Acceptance, type Metric, type Row } from '@/lib/acceptance-model';
import { fixed } from '@/lib/format';
import type { Lang } from '@/lib/i18n';
import { sortBy, type Direction, type SortState, type SortValue } from '@/lib/sort';
import { useSort } from '@/lib/use-sort';
import { BarLine } from './bar-line';
import { SortHead, SortStatus } from './sort-head';

type BoardKey = 'repo' | 'goFiles' | 'peer' | 'ours' | 'ratio';

const viewKeys: readonly ViewKey[] = [...phases, 'mem'];

const firstDirection: Record<BoardKey, Direction> = { repo: 'asc', goFiles: 'desc', peer: 'asc', ours: 'asc', ratio: 'desc' };

const defaultSort: SortState<BoardKey> = { key: 'goFiles', dir: 'desc' };

const secs = (lang: Lang, s: number) => `${fixed(lang, s, s < 10 ? 2 : s < 100 ? 1 : 0)} s`;

const cellOf = (r: Row, v: ViewKey) => (v === 'mem' ? r.cells.cold.mem : r.cells[v].wall);

function valueOf(view: ViewKey) {
  return (r: Row, key: BoardKey): SortValue => {
    if (key === 'repo') return r.repo;
    if (key === 'goFiles') return r.goFiles;
    return cellOf(r, view)[key];
  };
}

function Pair({ peer, ours, format }: { peer: number; ours: number; format: (n: number) => string }) {
  const top = Math.max(peer, ours);
  return (
    <span className="bx-lines">
      <BarLine share={(peer / top) * 100} valueClass="acc-peer">{format(peer)}</BarLine>
      <BarLine share={(ours / top) * 100} valueClass="acc-ours" ours>{format(ours)}</BarLine>
    </span>
  );
}

const RepoRow = memo(function RepoRow({ r, view, lang }: { r: Row; view: ViewKey; lang: Lang }) {
  const t = copy[lang];
  const value = view === 'mem' ? (n: number) => `${fixed(lang, n, 0)} MiB` : (n: number) => secs(lang, n);
  const metric: Metric = view === 'mem' ? 'mem' : 'wall';
  const cell = cellOf(r, view);
  return (
    <tr>
      <th scope="row">
        <a href={`https://github.com/${r.repo}/tree/${r.commit}`} target="_blank" rel="noopener noreferrer">
          {r.repo}
        </a>
      </th>
      <td className="bx-num" data-label={t.goFiles}>{fixed(lang, r.goFiles, 0)}</td>
      <td data-label={t.views[view]}>
        <Pair peer={cell.peer} ours={cell.ours} format={value} />
      </td>
      <td className="bx-num acc-num" data-v={cell.verdict} data-label={view === 'mem' ? t.memRatio : t.ratio}>
        <span className="bx-big">{times(lang, cell.ratio)}</span>
        {cell.verdict === 'slower' ? <Badge tone="wait">{t.verdict[metric].slower}</Badge> : null}
        {cell.verdict === 'faster' || cell.verdict === 'tie' ? <span className="bx-sub">{t.verdict[metric][cell.verdict]}</span> : null}
      </td>
    </tr>
  );
});

/** Every comparable repository under the phase the reader picks, in the order the reader picks. */
export function AcceptanceRepos({ rows, lang }: { rows: Acceptance['rows']; lang: Lang }) {
  const t = copy[lang];
  const { sort, touched, onSort } = useSort(defaultSort, firstDirection);
  const [picked, setPicked] = useState<ViewKey>('cold');
  const ratioName = (v: ViewKey) => (v === 'mem' ? t.memRatio : t.ratio);
  const names: Record<BoardKey, string> = { repo: t.repo, goFiles: t.goFiles, peer: 'golangci-lint', ours: 'vxlint', ratio: ratioName(picked) };
  return (
    <>
      <div className="bx-controls">
        <Segmented label={t.view} value={picked} choices={viewKeys.map((v) => ({ value: v, label: t.views[v] }))} onChange={setPicked} />
      </div>
      <p className="acc-legend">
        <span className="bx-key">golangci-lint</span>
        <span className="bx-key" data-ours="">vxlint</span>
      </p>
      <div className="acc-scroll" tabIndex={0} role="region" aria-label={t.repos}>
        {viewKeys.map((v) => (
          <table key={v} className="acc-table bx-table bx-stack" data-view={v} data-off={v === picked ? undefined : ''}>
            <caption className="sr-only">{`${t.repos}: ${t.views[v]}`}</caption>
            <colgroup>
              <col />
              <col />
              <col />
              <col />
            </colgroup>
            <thead data-sortable="">
              <tr>
                <SortHead keys={[['repo', names.repo]]} sort={sort} onSort={onSort} />
                <SortHead keys={[['goFiles', names.goFiles]]} sort={sort} onSort={onSort} cell={{ className: 'bx-num' }} />
                <SortHead keys={[['peer', names.peer], ['ours', names.ours]]} sort={sort} onSort={onSort} />
                <SortHead keys={[['ratio', ratioName(v)]]} sort={sort} onSort={onSort} cell={{ className: 'bx-num' }} />
              </tr>
            </thead>
            <tbody>
              {sortBy(rows, sort, valueOf(v)).map((r) => (
                <RepoRow key={r.repo} r={r} view={v} lang={lang} />
              ))}
            </tbody>
          </table>
        ))}
      </div>
      <SortStatus text={touched ? t.sorted(names[sort.key], sort.dir) : ''} />
    </>
  );
}
