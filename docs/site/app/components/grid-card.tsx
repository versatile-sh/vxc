import { Fold } from '@/kit';
import { viewsCopy } from '@/lib/bench-copy';
import { upTo } from '@/lib/format';
import { takeaway, type CaseInfo, type GridRow } from '@/lib/grid-model';
import { times } from '@/lib/grid-format';
import { useGrid } from './grid-context';
import { CorpusName } from './grid-corpus';

/** What one case compares, its takeaway, and the repositories and modes behind it. */
export function CaseCard({ id, info, rows }: { id: string; info: CaseInfo | undefined; rows: GridRow[] }) {
  const { bench, lang, t } = useGrid();
  const k = takeaway(rows);
  const range = (r: [number, number] | null) => (r ? (r[0] === r[1] ? times(r[0], lang) : `${upTo(lang, r[0], r[0] >= 100 ? 0 : 1)}–${times(r[1], lang)}`) : null);
  const line = info?.takeaway?.[lang] ?? t.takeaway({ tool: k.tools.join(', '), peer: k.peers.join(', '), faster: range(k.faster), cpu: range(k.cpu), rss: range(k.rss), differ: k.differ, unchecked: k.unchecked });
  const modes = [...new Set(rows.map((r) => r.mode))];
  const corpora = [...new Set(rows.map((r) => r.corpus))];
  const counts = [...new Map(rows.filter((r) => r.findings !== null).map((r) => [r.corpus, r.findings!])).entries()];
  const facts = (cid: string) => {
    const c = bench.corpora.find((x) => x.id === cid);
    return [c?.size, c?.files ? `${upTo(lang, c.files, 0)} ${viewsCopy[lang].goFiles}` : null, c?.pin ? `${viewsCopy[lang].commit} ${c.pin}` : null].filter(Boolean).join(' · ');
  };
  return (
    <article className="grid-card k-card bx-box" aria-labelledby={id}>
      <h3 id={id}>{info?.title[lang] ?? rows[0]?.case}</h3>
      {info ? <p className="grid-about">{info.about[lang]}</p> : null}
      <p className="grid-takeaway">
        <b>{t.card.takeaway}</b> {line}
      </p>
      <div>
      <Fold title={t.card.about}>
      {info ? (
        <>
          <div className="grid-card-cols">
            <section>
              <h4>{t.card.finds}</h4>
              <p>{info.finds[lang]}</p>
              <figure>
                <figcaption>{t.card.example}</figcaption>
                <pre>
                  {info.example.map((e) => (
                    <code key={e.rule}>
                      <span>{e.code}</span>
                      <b>{e.rule}</b>
                    </code>
                  ))}
                </pre>
              </figure>
            </section>
            <section>
              <h4>{t.card.peer}</h4>
              <p>{info.peer[lang]}</p>
            </section>
            <section>
              <h4>{t.card.identical}</h4>
              <p>{info.identical[lang]}</p>
              {counts.length ? (
                <p className="grid-counts">
                  <span>{t.card.findings}:</span>{' '}
                  {counts.map(([c, n]) => (
                    <span key={c} >
                      <CorpusName id={c} bench={bench} lang={lang} plain /> {upTo(lang, n, 0)}
                    </span>
                  ))}
                </p>
              ) : null}
            </section>
          </div>
        </>
      ) : null}
      <dl className="grid-card-facts k-facts">
        <div>
          <dt>{t.card.run}</dt>
          <dd>
            <ul>
              {modes.map((m) => (
                <li key={m}>
                  <b>{t.modes[m].name}</b>: {t.modes[m].help}
                </li>
              ))}
            </ul>
          </dd>
        </div>
        <div>
          <dt>{t.card.repos}</dt>
          <dd>
            <ul>
              {corpora.map((c) => (
                <li key={c}>
                  <b>
                    <CorpusName id={c} bench={bench} lang={lang} />
                  </b>
                  : {viewsCopy[lang].corpora[c] ?? ''}
                  <span className="bx-muted"> · {facts(c)}</span>
                </li>
              ))}
            </ul>
          </dd>
        </div>
      </dl>
      </Fold>
      </div>
    </article>
  );
}

