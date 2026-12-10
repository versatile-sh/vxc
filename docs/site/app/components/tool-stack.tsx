import { useEffect, useRef, useState, type CSSProperties } from 'react';
import { Link } from '@/components/site-link';
import { badge } from '@/lib/skin';
import type { StackCard } from '@/lib/tool-stack';

type Copy = { label: string; replaces: string; stamp: string; guide: string; preview: string };

function Chart({ chart }: { chart: NonNullable<StackCard['chart']> }) {
  return (
    <div className="stack-chart">
      <h4 className="stack-chart-title">{chart.title}</h4>
      <p className="stack-chart-sub">{chart.sub}</p>
      <div className="stack-groups">
        {chart.groups.map((group) => (
          <div key={group.label} className="stack-group">
            <span className="stack-group-name">
              <strong>
                {group.label.split('/').map((part, index, all) => (
                  <span key={index}>
                    {part}
                    {index < all.length - 1 ? (
                      <>
                        /<wbr />
                      </>
                    ) : null}
                  </span>
                ))}
              </strong>
              {group.sub ? <small>{group.sub}</small> : null}
            </span>
            <span className="stack-group-bars">
              {group.bars.map((bar) => (
                <span key={bar.name} className="stack-bar-row" data-ours={bar.ours || undefined} title={bar.name}>
                  <span className="stack-bar-track" aria-hidden="true">
                    <span className="stack-bar" style={{ '--share': bar.share } as CSSProperties} />
                  </span>
                  <span className="stack-bar-value">
                    <span className="sr-only">{bar.name} </span>
                    {bar.text}
                  </span>
                </span>
              ))}
            </span>
          </div>
        ))}
      </div>
      <p className="stack-chart-note">{chart.note}</p>
    </div>
  );
}

/** One tool per card, stacked down the page beside a rail that stays in view: each card shows the tool on its own colour (the commands from its guide, the tools it replaces struck through, a stamp) and its published numbers on the dark half; a card lights up, strikes its peers and grows its bars the first time it scrolls in, and the rail follows the card in view. */
export function ToolStack({ cards, t }: { cards: readonly StackCard[]; t: Copy }) {
  const root = useRef<HTMLDivElement>(null);
  const [active, setActive] = useState(cards[0]?.id ?? '');
  const ids = cards.map((card) => card.id).join(' ');
  useEffect(() => {
    const host = root.current;
    if (!host) return;
    const articles = [...host.querySelectorAll<HTMLElement>('.stack-card')];
    if (typeof IntersectionObserver === 'undefined' || matchMedia('(prefers-reduced-motion: reduce)').matches) {
      articles.forEach((article) => (article.dataset.seen = ''));
    }
    const reveal = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting || !(entry.target instanceof HTMLElement)) continue;
          entry.target.dataset.seen = '';
          reveal.unobserve(entry.target);
        }
      },
      { rootMargin: '0px 0px -20% 0px' },
    );
    const spy = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) if (entry.isIntersecting && entry.target instanceof HTMLElement && entry.target.dataset.tool) setActive(entry.target.dataset.tool);
      },
      { rootMargin: '-45% 0px -50% 0px' },
    );
    articles.forEach((article) => {
      reveal.observe(article);
      spy.observe(article);
    });
    return () => {
      reveal.disconnect();
      spy.disconnect();
    };
  }, [ids]);
  return (
    <div ref={root} className="stack">
      <nav className="stack-rail" aria-label={t.label}>
        <ul>
          {cards.map((card) => (
            <li key={card.id}>
              <a href={`#tool-${card.id}`} aria-current={card.id === active ? 'true' : undefined}>
                {card.id}
              </a>
            </li>
          ))}
        </ul>
      </nav>
      <div className="stack-cards">
        {cards.map((card) => (
          <article key={card.id} id={`tool-${card.id}`} className="stack-card bubble" data-tool={card.id}>
            <div className="stack-face">
              <span className="stack-stamp" aria-hidden="true">
                <span>{t.stamp}</span>
                <strong>{card.replaces[0]}</strong>
              </span>
              <h3 className="stack-name">
                <span className="stack-head">{card.head}</span>
                {card.tail}
                {card.preview ? <span className={`${badge('planned')} stack-preview`}>{t.preview}</span> : null}
              </h3>
              <p className="stack-what">{card.what}</p>
              <p className="stack-replaces-label">{t.replaces}</p>
              <ul className="stack-replaces">
                {card.replaces.map((peer) => (
                  <li key={peer}>
                    <s>{peer}</s>
                  </li>
                ))}
              </ul>
              <pre className="stack-term">
                <code>
                  {card.commands.map((command) => (
                    <span key={command} className="stack-line">
                      <span className="stack-prompt" aria-hidden="true">
                        ${' '}
                      </span>
                      {command}
                    </span>
                  ))}
                </code>
              </pre>
              <Link className="stack-guide" to={card.to} target={card.to.startsWith('http') ? '_blank' : undefined} rel={card.to.startsWith('http') ? 'noopener noreferrer' : undefined}>
                {t.guide} <span aria-hidden="true">→</span>
              </Link>
            </div>
            <div className="stack-data">{card.chart ? <Chart chart={card.chart} /> : null}</div>
          </article>
        ))}
      </div>
    </div>
  );
}
