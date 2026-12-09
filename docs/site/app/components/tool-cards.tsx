import { Link } from 'react-router';
import { ArrowRight, ExternalLink } from 'lucide-react';
import { proven, type Verdict } from '@/lib/bench-model';
import { opensInNewTab } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import { badge } from '@/lib/skin';

type Tool = { id: string; name: string; what: string; href: string };
type Family = { id: string; name: string; what: string; href: string; preview: boolean };
type Copy = { same: string; guide: string; bench: string; more: string; preview: string };

const commands: Record<string, { lines: string[]; bench: string }> = {
  vxlint: { lines: ['vxlint', 'vxlint -typed', 'vxlint -format github'], bench: '/docs/guide/linter/benchmarks' },
  vxfmt: { lines: ['vxfmt -l .', 'vxfmt -w .', 'vxfmt migrate'], bench: '/docs/guide/benchmarks' },
};

/** The shipped tools as large cells, then the other tools of versatile.sh as small ones; the cells sit in the page grid and light up on hover. */
export function ToolCards({ tools, family, verdicts, lang, p, t }: { tools: Tool[]; family: Family[]; verdicts: Verdict[]; lang: Lang; p: string; t: Copy }) {
  const big = tools.filter((tool) => commands[tool.id]);
  return (
    <div className="cells tool-cells">
      {big.map((tool) => {
        const info = commands[tool.id]!;
        const same = [...new Set(verdicts.filter((v) => v.tool === tool.id && proven(v)).map((v) => v.peer))];
        return (
          <article key={tool.id} id={`tool-${tool.id}`} className="cell tool-big">
            <h3 className="tool-title">{tool.name}</h3>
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
      <h3 className="cell tool-more">{t.more}</h3>
      {family.map((item) => {
        const internal = item.href.startsWith('/');
        const inner = (
          <>
            <span className="tool-small-name">
              {item.name}
              {item.preview ? <span className={`${badge('planned')} status-badge`}>{t.preview}</span> : null}
            </span>
            <span className="tool-text">{item.what}</span>
            {internal ? null : <ExternalLink className="corpus-link-icon" aria-hidden="true" />}
          </>
        );
        return internal ? (
          <Link key={item.id} className="cell tool-small" to={`${p}${item.href}`}>
            {inner}
          </Link>
        ) : (
          <a key={item.id} className="cell tool-small" href={item.href} target="_blank" rel="noopener noreferrer">
            {inner}
            <span className="sr-only"> ({opensInNewTab[lang]})</span>
          </a>
        );
      })}
    </div>
  );
}
