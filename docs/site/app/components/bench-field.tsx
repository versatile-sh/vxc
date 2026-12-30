import { Badge, Facts, Fold } from '@/kit';
import type { ViewsCopy } from '@/lib/bench-copy';
import type { BenchViewData } from '@/lib/bench-model';

/** The tactics that were tried, before and after. */
export function Hood({ bench, t }: { bench: BenchViewData; t: ViewsCopy }) {
  return (
    <div className="views-body bx">
      <p className="view-lead">{t.hood.lead}</p>
      <div>
        {bench.tactics.map((x) => (
          <Fold
            key={x.name}
            title={
              <span className="bx-sum">
                <span>{x.name}</span>
                <Badge tone={/^kept/i.test(x.status) ? 'good' : 'plain'}>{x.status}</Badge>
              </span>
            }
          >
            <Facts items={[[t.hood.before, x.before], [t.hood.after, x.after]]} />
          </Fold>
        ))}
      </div>
    </div>
  );
}

/** What the peers have and how they measure. */
export function MarketView({ bench, t }: { bench: BenchViewData; t: ViewsCopy }) {
  const m = bench.market.vxlint;
  return (
    <div className="views-body bx">
      <p className="view-lead">{t.market.checklistLead}</p>
      <table className="bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.market.feature}</th>
            <th scope="col">{t.market.peers}</th>
            <th scope="col">{t.market.status}</th>
          </tr>
        </thead>
        <tbody>
          {m.completeness.map((f) => (
            <tr key={f.feature}>
              <th scope="row">{f.feature}</th>
              <td data-label={t.market.peers}>{f.peers}</td>
              <td data-label={t.market.status}>{f.status}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="view-lead">{t.market.landscapeLead}</p>
      <table className="bx-table bx-stack">
        <thead>
          <tr>
            <th scope="col">{t.tool}</th>
            <th scope="col">{t.market.approach}</th>
            <th scope="col">{t.market.measured}</th>
          </tr>
        </thead>
        <tbody>
          {m.landscape.map((l) => (
            <tr key={l.tool}>
              <th scope="row">
                {l.source ? <a href={l.source}>{l.tool}</a> : l.tool}
                <span className="bx-sub">
                  {t.market.license}: {l.license}
                </span>
              </th>
              <td data-label={t.market.approach}>{l.approach}</td>
              <td data-label={t.market.measured}>{l.numbers}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

