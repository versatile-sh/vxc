import type { CSSProperties } from 'react';
import { Link } from 'react-router';
import { ArrowRight } from 'lucide-react';
import { logShare, rungs } from '@/lib/axis';
import type { Lang } from '@/lib/i18n';
import type { Strip, StripRow } from '@/lib/strip';
import { isProduct, ProductGlyph } from './product-glyph';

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

const labelled = (marks: number[]) => marks.filter((_, index) => index % 2 === 0);

function Row({ row, top, lang, t, p }: { row: StripRow; top: number; lang: Lang; t: Copy; p: string }) {
  const { measure } = row;
  const peer = row.version ? `${row.peer} ${row.version}` : row.peer;
  return (
    <li className="cell strip-row" data-pending={measure ? undefined : ''}>
      <div className="strip-who">
        <Link className="strip-tool" to={`${p}${row.href}`}>
          {isProduct(row.tool) ? <ProductGlyph id={row.tool} className="strip-glyph" /> : null}
          {row.tool}
        </Link>
        <span className="strip-scenario">{t.scenario[row.scenario]}</span>
        <span className="strip-peer">
          {t.vs} {peer}
        </span>
      </div>
      {measure ? (
        <>
          <div className="strip-chart" aria-hidden="true">
            <span className="strip-rail">
              <span className="strip-range" style={{ '--from': logShare(measure.lo, top), '--to': logShare(measure.hi, top) } as CSSProperties} />
              <span className="strip-median" style={at(logShare(measure.median, top))} />
            </span>
          </div>
          <div className="strip-figure">
            <p className="strip-number">
              <strong>{times(lang, measure.median)}</strong> {t.faster}
            </p>
            <p className="strip-detail">{fill(t.median, { n: String(measure.repos) })}</p>
            <p className="strip-detail">{fill(t.range, { lo: times(lang, measure.lo), hi: times(lang, measure.hi) })}</p>
          </div>
        </>
      ) : (
        <p className="strip-pending">{t.pending}</p>
      )}
    </li>
  );
}

/** The speed of each tool over the tool it replaces, from the site's published records: one range bar per row on a shared log scale, the median beside it in words; a row with no measure shows its status only. */
export function BenchStrip({ strip, lang, t, p, all }: { strip: Strip; lang: Lang; t: Copy; p: string; all: string }) {
  const marks = rungs(strip.top);
  const named = labelled(marks);
  return (
    <ul className="cells strip" style={{ '--rungs': strip.top } as CSSProperties}>
      {strip.rows.map((row) => (
        <Row key={`${row.tool}-${row.scenario}`} row={row} top={strip.top} lang={lang} t={t} p={p} />
      ))}
      <li className="cell strip-row strip-foot">
        <div className="strip-who">
          <span className="strip-detail">{t.axis}</span>
        </div>
        <div className="strip-chart strip-scale" aria-hidden="true">
          <ol>
            {named.map((mark) => (
              <li key={mark} style={at(logShare(mark, strip.top))}>
                {mark}×
              </li>
            ))}
          </ol>
        </div>
        <div className="strip-figure">
          <Link className="strip-all" to={all}>
            {t.all}
            <ArrowRight aria-hidden="true" />
          </Link>
        </div>
      </li>
    </ul>
  );
}
