import { Badge, Card as Box } from '@/kit';
import type { Summary } from '@/lib/grid-model';
import { minutes, seconds, usd } from '@/lib/grid-format';
import { useGrid } from './grid-context';

/** What a month of runs saves, projected from the measured rows. */
export function Strip({ s }: { s: Summary }) {
  const { grid, lang, t } = useGrid();
  const price = grid.prices;
  const m = s.method;
  const how = [`${m.n} ${t.method.runs.toLowerCase()}`, m.cache, `${t.method.load}: ${m.load ?? t.method.notRecorded}`, m.binary_commit ? `${t.method.binary} ${m.binary_commit}` : null, m.corpus_commit ? `${t.method.corpus} ${m.corpus_commit}` : null, m.session].filter(Boolean).join(' · ');
  const cells: { key: string; label: string; saved: string; from: string; to: string }[] = [
    { key: 'cpu', label: t.strip.cpu, saved: seconds(s.cpu_s_per_run.peer - s.cpu_s_per_run.ours, lang), from: seconds(s.cpu_s_per_run.peer, lang), to: seconds(s.cpu_s_per_run.ours, lang) },
    { key: 'ci', label: t.strip.ci, saved: minutes(s.ci_min_per_month.peer - s.ci_min_per_month.ours, lang), from: minutes(s.ci_min_per_month.peer, lang), to: minutes(s.ci_min_per_month.ours, lang) },
    { key: 'usd', label: t.strip.usd, saved: usd(s.usd_per_month.peer - s.usd_per_month.ours, lang), from: usd(s.usd_per_month.peer, lang), to: usd(s.usd_per_month.ours, lang) },
  ];
  return (
    <Box className="grid-strip bx" role="region" aria-label={t.strip.title}>
      <div className="bx-head">
        <h2>{t.strip.title}</h2>
        {s.unbacked ? (
          <span className="grid-chip" title={s.unbacked}>
            <Badge tone="wait">{t.backing.unbacked.label}</Badge>
          </span>
        ) : null}
        <p className="bx-muted">{s.scope[lang]}</p>
      </div>
      <dl className="bx-scope">
        {cells.map((c) => (
          <div key={c.key} data-k={c.key}>
            <dt className="bx-muted">{c.label}</dt>
            <dd>
              <span className="bx-big">
                {c.saved} {t.strip.saved}
              </span>
              <span className="bx-muted">
                {t.strip.peers} {c.from} → {t.strip.sdk} {c.to}
              </span>
            </dd>
          </div>
        ))}
      </dl>
      <p className="bx-note">
        <span>{t.strip.covers}: {s.covers.join(', ')}.</span> {s.missing.length ? <span>{t.strip.missing}: {s.missing.join(', ')}.</span> : null}
      </p>
      <p className="bx-note">
        {t.strip.footnote}: {how}. {t.strip.projection(`${price.usd_per_ci_minute} USD`, price.accessed)}
        {s.unbacked ? ` ${t.strip.unbacked}: ${s.unbacked}.` : ''}
      </p>
    </Box>
  );
}

