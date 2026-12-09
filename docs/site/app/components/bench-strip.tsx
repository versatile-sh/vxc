import type { CSSProperties } from 'react';
import { Link } from 'react-router';
import { ArrowRight } from 'lucide-react';
import { logShare, rungs } from '@/lib/axis';
import type { Lang } from '@/lib/i18n';
import type { Strip, StripRow } from '@/lib/strip';
import { Platypus } from './platypus';

type Copy = {
  scenario: Record<StripRow['scenario'], string>;
  median: string;
  range: string;
  faster: string;
  pending: string;
  vs: string;
  axis: string;
  all: string;
};

const fill = (text: string, values: Record<string, string>) => text.replace(/\{(\w+)\}/g, (_, key: string) => values[key] ?? '');

const times = (lang: Lang, x: number) => {
  const digits = x >= 10 ? 0 : 1;
  return `${new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: digits, minimumFractionDigits: digits }).format(x)}×`;
};

const at = (share: number) => ({ '--at': share }) as CSSProperties;

function Row({ row, top, lang, t, p }: { row: StripRow; top: number; lang: Lang; t: Copy; p: string }) {
  const { measure } = row;
  const peer = row.version ? `${row.peer} ${row.version}` : row.peer;
  return (
    <li className="strip-row">
      <div className="cell strip-who">
        <Link className="strip-tool" to={`${p}${row.href}`}>
          {row.tool}
        </Link>
        <span className="strip-scenario">{t.scenario[row.scenario]}</span>
        <span className="strip-peer">
          {t.vs} {peer}
        </span>
      </div>
      <div className="cell strip-track" aria-hidden="true">
        <div className="strip-axis">
          {measure ? (
            <>
              <span className="strip-range" style={{ '--from': logShare(measure.lo, top), '--to': logShare(measure.hi, top) } as CSSProperties} />
              <span className="strip-spot" style={at(logShare(measure.median, top))} />
            </>
          ) : null}
        </div>
      </div>
      <div className="cell strip-figure">
        {measure ? (
          <>
            <p className="strip-number">
              <strong>{times(lang, measure.median)}</strong> {t.faster}
            </p>
            <p className="strip-detail">{fill(t.median, { n: String(measure.repos) })}</p>
            <p className="strip-detail">{fill(t.range, { lo: times(lang, measure.lo), hi: times(lang, measure.hi) })}</p>
          </>
        ) : (
          <p className="strip-pending">{t.pending}</p>
        )}
      </div>
    </li>
  );
}

/** The speed of each tool over the tool it replaces, from the site's published records, on one log axis; the platypus stands in its own cell beside the rows. */
export function BenchStrip({ strip, lang, t, p, all, stage }: { strip: Strip; lang: Lang; t: Copy; p: string; all: string; stage: number }) {
  const marks = rungs(strip.top);
  return (
    <ul className="cells strip" style={{ '--rungs': strip.top, '--rows': strip.rows.length + 1 } as CSSProperties}>
      <li className="cell strip-mascot" aria-hidden="true">
        <Platypus stage={stage} />
      </li>
      {strip.rows.map((row) => (
        <Row key={`${row.tool}-${row.scenario}`} row={row} top={strip.top} lang={lang} t={t} p={p} />
      ))}
      <li className="strip-row strip-foot">
        <div className="cell strip-who">
          <span className="strip-detail">{t.axis}</span>
        </div>
        <div className="cell strip-track" aria-hidden="true">
          <ol className="strip-axis strip-scale">
            {marks.map((mark) => (
              <li key={mark} style={at(logShare(mark, strip.top))}>
                {mark}×
              </li>
            ))}
          </ol>
        </div>
        <div className="cell strip-figure">
          <Link className="strip-all" to={all}>
            {t.all}
            <ArrowRight aria-hidden="true" />
          </Link>
        </div>
      </li>
    </ul>
  );
}
