import { Link } from '@/components/site-link';
import { ArrowRight, ArrowUpRight } from 'lucide-react';
import { proven, type ParityVerdict } from '@/lib/bench-model';
import { opensInNewTab } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import { badge } from '@/lib/skin';
import { isProduct, ProductGlyph } from './product-glyph';
import { hasIllustration, ProductIllustration } from './product-illustration';

type Tool = { id: string; name: string; what: string; href: string };
type Family = { id: string; name: string; what: string; href: string; preview: boolean };
type Copy = { same: string; guide: string; bench: string; more: string; preview: string };

const commands: Record<string, { lines: string[]; bench: string }> = {
  vxlint: { lines: ['vxlint', 'vxlint -typed', 'vxlint -format github'], bench: '/docs/guide/linter/benchmarks' },
  vxfmt: { lines: ['vxfmt -l .', 'vxfmt -w .', 'vxfmt migrate'], bench: '/docs/guide/benchmarks' },
};

/** The shipped tools as large cells in the page grid, then the other tools of versatile.sh as linked cards that lift on hover. */
export function ToolCards({ tools, family, verdicts, lang, p, t }: { tools: Tool[]; family: Family[]; verdicts: ParityVerdict[]; lang: Lang; p: string; t: Copy }) {
  const big = tools.filter((tool) => commands[tool.id]);
  return (
    <>
      <div className="cells tool-cells">
        {big.map((tool) => {
          const info = commands[tool.id]!;
          const same = [...new Set(verdicts.filter((v) => v.tool === tool.id && proven(v)).map((v) => v.peer))];
          return (
            <article key={tool.id} id={`tool-${tool.id}`} className="cell tool-big">
              <h3 className="tool-title">
                {isProduct(tool.id) ? <ProductGlyph id={tool.id} className="tool-glyph" /> : null}
                {tool.name}
              </h3>
              <p className="tool-text">{tool.what}</p>
              {same.length ? (
                <p className="tool-same">
                  <span>{t.same}</span>
                  {same.map((s) => (
                    <code key={s}>{s}</code>
                  ))}
                </p>
              ) : null}
              <pre className="tool-term">
                <code>
                  {info.lines.map((line) => (
                    <span key={line} className="tool-line">
                      <span className="prompt">$ </span>
                      {line}
                    </span>
                  ))}
                </code>
              </pre>
              <p className="tool-links">
                <Link to={`${p}${tool.href}`}>{t.guide}</Link>
                <Link to={`${p}${info.bench}`} className="tool-cta">
                  {t.bench}
                  <ArrowRight aria-hidden="true" />
                </Link>
              </p>
            </article>
          );
        })}
      </div>
      <section className="family" aria-labelledby="family-title">
        <h3 id="family-title" className="family-title">
          {t.more}
        </h3>
        <ul className="family-list">
          {family.map((item) => (
            <li key={item.id}>
              <FamilyCard item={item} lang={lang} p={p} preview={t.preview} />
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}

function FamilyCard({ item, lang, p, preview }: { item: Family; lang: Lang; p: string; preview: string }) {
  const internal = item.href.startsWith('/');
  const Go = internal ? ArrowRight : ArrowUpRight;
  const inner = (
    <>
      <span className="family-top">
        {hasIllustration(item.id) ? <ProductIllustration id={item.id} className="family-illustration" /> : isProduct(item.id) ? <ProductGlyph id={item.id} className="family-glyph round" /> : null}
        <Go className="family-go" aria-hidden="true" />
      </span>
      <span className="family-name">
        {item.name}
        {item.preview ? <span className={badge('planned')}>{preview}</span> : null}
      </span>
      <span className="family-what">{item.what}</span>
    </>
  );
  return internal ? (
    <Link className="family-card bubble" to={`${p}${item.href}`}>
      {inner}
    </Link>
  ) : (
    <a className="family-card bubble" href={item.href} target="_blank" rel="noopener noreferrer">
      {inner}
      <span className="sr-only"> ({opensInNewTab[lang]})</span>
    </a>
  );
}
