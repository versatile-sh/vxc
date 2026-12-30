import { Badge, Button, Facts, Icon } from '@/kit';
import { floorRatio, type GridRow, type OrderKey, type Sort } from '@/lib/grid-model';
import { upTo } from '@/lib/format';
import { minutes, percent, seconds, times, usd } from '@/lib/grid-format';
import { repoUrl } from '@/lib/shared';
import { BarLine } from './bar-line';
import { useGrid } from './grid-context';
import { CorpusName, corpusName } from './grid-corpus';
import { SortHead } from './sort-head';

type RowProps = { r: GridRow; open: boolean; onToggle: () => void; dock: string };

function details({ r, bench, lang, t, grid }: { r: GridRow } & ReturnType<typeof useGrid>): [string, string | null][] {
  const price = grid.prices;
  const pair = (ours: string, peer: string) => `${t.sub.ours} ${ours} · ${t.sub.peer} ${peer}`;
  return [
    [t.heads.cpu.label, pair(seconds(r.cpu_s.ours, lang), seconds(r.cpu_s.peer, lang))],
    [t.heads.rss.label, pair(`${upTo(lang, r.rss_mb.ours, 0)} MB`, `${upTo(lang, r.rss_mb.peer, 0)} MB`)],
    [t.heads.rank.label, `${r.rank.place}/${r.rank.of}`],
    [t.heads.saved.label, r.economics ? `${usd(r.economics.usd_saved_1k, lang)} · ${minutes(r.economics.ci_min_saved_1k, lang)}` : null],
    [t.method.peer, `${r.peer}${r.peer_version ? ` ${r.peer_version}` : ''}`],
    [t.method.runs, String(r.n)],
    [t.method.mode, `${t.modes[r.mode].name}: ${t.modes[r.mode].help}`],
    [t.method.format, t.backing[r.backing].help],
    [t.method.records, [r.records.ours && `${r.tool} ${r.records.ours}`, r.records.peer && `${r.peer} ${r.records.peer}`].filter(Boolean).join(' · ') || null],
    [t.method.unbacked, r.unbacked],
    [t.method.cache, r.cache],
    [t.method.load, r.load ?? t.method.notRecorded],
    [t.method.binary, r.binary_commit],
    [t.method.binaryHash, r.binary_sha256],
    [t.method.peerBinary, r.peer_sha256],
    [t.method.corpus, `${corpusName(r.corpus, bench)} ${r.corpus_commit ?? ''}`.trim()],
    [t.method.findings, r.findings === null ? null : upTo(lang, r.findings, 0)],
    [t.method.price, `${price.usd_per_ci_minute} USD / min, ${price.accessed}`],
  ];
}

function Row({ r, open, onToggle, dock }: RowProps) {
  const context = useGrid();
  const { bench, lang, t } = context;
  const price = context.grid.prices;
  const shown = r.ratio !== null && r.pct_better !== null && r.equal_output !== false;
  const worse = r.ratio !== null && r.ratio < 1;
  const eq = r.equal_output === true ? t.equal.yes : r.equal_output === false ? t.equal.no : t.equal.unknown;
  const where = [r.scope, t.modes[r.mode].name].filter(Boolean).join(' · ');
  const top = Math.max(r.wall_s.ours, r.wall_s.peer);
  const none = (why: string) => (
    <span className="grid-none" title={why}>
      —
    </span>
  );
  const more = `${dock}-${r.id}`;
  return (
    <>
      <tr className="grid-row" data-worse={worse || undefined}>
        <th scope="row" className="grid-repo">
          <span className="grid-name">
            <CorpusName id={r.corpus} bench={bench} lang={lang} />
          </span>
          <span className="bx-sub">
            {r.peer} {r.peer_version ?? ''}
          </span>
          <span className="bx-sub">{where}</span>
        </th>
        <td data-label={t.heads.latency.label}>
          <span className="bx-lines">
            <BarLine share={(r.wall_s.peer / top) * 100}>{seconds(r.wall_s.peer, lang)}</BarLine>
            <BarLine share={(r.wall_s.ours / top) * 100} valueClass="grid-ours" ours>{seconds(r.wall_s.ours, lang)}</BarLine>
          </span>
        </td>
        <td className="bx-num" data-label={t.sort.speedup}>
          {shown ? (
            <>
              <span className="grid-ratio bx-big" data-floor={r.ratio! >= floorRatio ? 'met' : 'below'}>{times(r.ratio!, lang)}</span>
              <span className="grid-pct bx-sub">{percent(r.pct_better!, lang)}</span>
            </>
          ) : (
            <>
              <span className="bx-big">{none(r.equal_output === false ? t.equal.no : t.noRatio)}</span>
              <span className="bx-sub">{none(r.equal_output === false ? t.equal.no : t.noRatio)}</span>
            </>
          )}
        </td>
        <td className="grid-eq" data-label={t.heads.equal.label} data-equal={String(r.equal_output)}>
          <Badge tone={r.equal_output === true ? 'good' : r.equal_output === false ? 'bad' : 'wait'}>{r.equal_output === true ? '✓' : r.equal_output === false ? '✗' : '—'}</Badge>
          <span className="sr-only">{eq}</span>
          {r.prelim ? (
            <span className="grid-chip" title={t.prelimHelp}>
              <Badge tone="wait">{t.prelim}</Badge>
            </span>
          ) : null}
          <span className="grid-record bx-sub" data-backing={r.backing} title={t.backing[r.backing].help}>
            <span className="grid-backing">{t.backing[r.backing].label}</span>
          </span>
          <Button quiet size="small" className="grid-open" aria-expanded={open} aria-controls={more} aria-label={`${t.method.open}: ${corpusName(r.corpus, bench)}, ${r.peer}, ${where}`} onClick={onToggle}>
            <Icon name={open ? 'x' : 'info'} />
          </Button>
        </td>
      </tr>
      <tr className="grid-more" id={more} data-open={open ? '' : undefined}>
        <td colSpan={4}>
          <Facts items={details({ r, ...context }).filter(([, v]) => v !== null)} />
          <p className="bx-note">
            {t.method.projection} <a href={`${repoUrl}/blob/main/docs/benchmarks/history.jsonl`}>{t.method.history}</a>
          </p>
        </td>
      </tr>
    </>
  );
}

/** The sortable table of one case: a row for each repository, opening to how it was measured. */
export function CaseTable({ id, rows, sort, onSort, selected, onSelect, dock }: { id: string; rows: GridRow[]; sort: Sort; onSort: (k: OrderKey) => void; selected: string | null; onSelect: (id: string | null) => void; dock: string }) {
  const { t } = useGrid();
  return (
    <table className="grid-table bx-table bx-stack" aria-labelledby={id}>
      <colgroup>
        <col />
        <col />
        <col />
        <col />
      </colgroup>
      <thead data-sortable="">
        <tr>
          <SortHead keys={[['corpus', t.heads.corpus.label], ['peer', t.heads.peer.label]]} sort={sort} onSort={onSort} cell={{ 'data-k': 'corpus' }} />
          <SortHead keys={[['latency', t.heads.latency.label], ['cpu', t.heads.cpu.label], ['rss', t.heads.rss.label]]} sort={sort} onSort={onSort} cell={{ 'data-k': 'latency' }} />
          <SortHead keys={[['ratio', t.sort.speedup]]} sort={sort} onSort={onSort} cell={{ 'data-k': 'ratio', className: 'bx-num' }} />
          <SortHead keys={[['equal', t.heads.equal.label]]} sort={sort} onSort={onSort} cell={{ 'data-k': 'equal' }} />
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <Row key={r.id} r={r} dock={dock} open={selected === r.id} onToggle={() => onSelect(selected === r.id ? null : r.id)} />
        ))}
      </tbody>
    </table>
  );
}

