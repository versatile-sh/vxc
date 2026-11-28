import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router';
import { ArrowRight } from 'lucide-react';
import { proven, type Verdict } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import type { RaceId, RaceTab } from '@/lib/race-model';
import { RaceChart, RaceTable } from './hero-race';

type ToolId = 'vxlint' | 'vxfmt' | 'vxtest';

type Tile = { id: ToolId; race: RaceId; commands: string[]; bench: string };

const tiles: Tile[] = [
  { id: 'vxlint', race: 'lint', commands: ['vxlint', 'vxlint -typed', 'vxlint -format github'], bench: '/docs/guide/linter/benchmarks' },
  { id: 'vxfmt', race: 'fmt', commands: ['vxfmt -l .', 'vxfmt -w .', 'vxfmt migrate'], bench: '/docs/guide/benchmarks' },
  { id: 'vxtest', race: 'test', commands: ['vxtest', 'vxtest -dry-run -explain', 'vxtest -all'], bench: '/docs/guide/benchmarks' },
];

type Copy = { rail: string; same: string; guide: string; bench: string; cpu: string; cpuUnit: string };

const LOCK_MS = 2500;

/** One tile per shipped tool beside a sticky rail of their names: what it does, the peers its verdicts prove it equal to, three commands, and the CPU time of the records the hero chart draws. A rail link scrolls to its tile once, and the rail keeps the tile it names current until the scroll ends. */
export function ToolTiles({ tools, race, verdicts, lang, p, t }: { tools: { id: string; name: string; what: string; href: string }[]; race: RaceTab[]; verdicts: Verdict[]; lang: Lang; p: string; t: Copy }) {
  const shown = tiles.filter((x) => tools.some((y) => y.id === x.id));
  const [current, setCurrent] = useState<ToolId | undefined>(shown[0]?.id);
  const list = useRef<HTMLDivElement>(null);
  const aimed = useRef<ToolId | null>(null);
  useEffect(() => {
    const root = list.current;
    if (!root || typeof IntersectionObserver === 'undefined') return;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const release = () => {
      aimed.current = null;
      clearTimeout(timer);
    };
    const seen = new IntersectionObserver(
      (entries) => {
        const top = entries.filter((e) => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
        if (!top) return;
        const id = top.target.id.replace('tool-', '') as ToolId;
        if (aimed.current && aimed.current !== id) return;
        release();
        setCurrent(id);
      },
      { rootMargin: '-35% 0px -55% 0px' },
    );
    for (const el of root.querySelectorAll('.kit-tile')) seen.observe(el);
    const aim = (event: Event) => {
      if (!(event.target instanceof Element) || !event.target.closest('.kit-rail a')) return;
      clearTimeout(timer);
      timer = setTimeout(release, LOCK_MS);
    };
    const stop = () => release();
    document.addEventListener('click', aim, true);
    window.addEventListener('wheel', stop, { passive: true });
    window.addEventListener('touchstart', stop, { passive: true });
    window.addEventListener('keydown', stop);
    return () => {
      seen.disconnect();
      release();
      document.removeEventListener('click', aim, true);
      window.removeEventListener('wheel', stop);
      window.removeEventListener('touchstart', stop);
      window.removeEventListener('keydown', stop);
    };
  }, []);
  return (
    <div className="kit">
      <nav className="kit-rail" aria-label={t.rail}>
        <ul>
          {shown.map((x) => (
            <li key={x.id}>
              <a
                href={`#tool-${x.id}`}
                onClick={() => {
                  aimed.current = x.id;
                  setCurrent(x.id);
                }}
                aria-current={current === x.id ? 'true' : undefined}
              >
                {x.id}
              </a>
            </li>
          ))}
        </ul>
      </nav>
      <div className="kit-tiles" ref={list}>
        {shown.map((x) => {
          const tool = tools.find((y) => y.id === x.id);
          const tab = race.find((r) => r.id === x.race);
          const same = [...new Set(verdicts.filter((v) => v.tool === x.id && proven(v)).map((v) => v.peer))];
          if (!tool) return null;
          return (
            <article key={x.id} id={`tool-${x.id}`} className="kit-tile">
              <div className="kit-card">
                <h3 className="kit-name">{tool.name}</h3>
                <p className="kit-what">{tool.what}</p>
                {same.length ? (
                  <p className="kit-same">
                    <span>{t.same}</span>
                    {same.map((s) => (
                      <code key={s}>{s}</code>
                    ))}
                  </p>
                ) : null}
                <pre className="kit-term">
                  <code>
                    {x.commands.map((c) => (
                      <span key={c} className="kit-line">
                        <span className="prompt">$ </span>
                        {c}
                      </span>
                    ))}
                  </code>
                </pre>
                <p className="kit-links">
                  <Link to={`${p}${tool.href}`}>{t.guide}</Link>
                  <Link to={`${p}${x.bench}`} className="kit-bench">
                    {t.bench}
                    <ArrowRight aria-hidden="true" />
                  </Link>
                </p>
              </div>
              {tab ? (
                <figure className="kit-fig">
                  <figcaption>
                    <span className="race-title">{t.cpu}</span>
                    <span className="race-unit">{t.cpuUnit}</span>
                  </figcaption>
                  <RaceChart tab={tab} metric="cpu" lang={lang} />
                  <RaceTable tab={tab} lang={lang} caption={`${t.cpu} · ${t.cpuUnit}`} />
                </figure>
              ) : null}
            </article>
          );
        })}
      </div>
    </div>
  );
}
