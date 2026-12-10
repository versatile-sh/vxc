import type { CSSProperties } from 'react';
import { Link } from '@/components/site-link';
import { fill } from '@/lib/acceptance-model';
import type { Lang } from '@/lib/i18n';
import { speedup, type RailItem, type RailModel } from '@/lib/rail';
import type { SampleLine } from '@/lib/rail-copy';
import { badge } from '@/lib/skin';
import type { StripScenario } from '@/lib/strip';
import { RailTabs } from './rail-tabs';

type Copy = {
  label: string;
  guide: string;
  preview: string;
  strip: { scenario: Record<StripScenario, string>; median: string; faster: string; vs: string };
};

const COMMENT = /\s+#\s/;

function Line({ line, width }: { line: SampleLine; width: number }) {
  if (line.kind === 'row') {
    return (
      <span className="rail-line">
        <span className="rail-name">{line.name.padEnd(width)}</span>
        <span className="rail-role">{line.text}</span>
      </span>
    );
  }
  if (line.kind === 'cmd') {
    const cut = line.text.search(COMMENT);
    return (
      <span className="rail-line">
        <span className="rail-prompt" aria-hidden="true">
          ${' '}
        </span>
        {cut < 0 ? line.text : line.text.slice(0, cut)}
        {cut < 0 ? null : <span className="rail-note">{line.text.slice(cut)}</span>}
      </span>
    );
  }
  return (
    <span className="rail-line" data-kind={line.kind}>
      {line.text}
    </span>
  );
}

function Panel({ item, items, lang, t }: { item: RailItem; items: readonly RailItem[]; lang: Lang; t: Copy }) {
  const width = Math.max(...item.sample.map((line) => (line.kind === 'row' ? line.name.length : 0))) + 2;
  return (
    <>
      <div className="rail-what">
        {items.map((entry) => (
          <p key={entry.id} data-on={entry.id === item.id || undefined} aria-hidden={entry.id === item.id ? undefined : true}>
            {entry.what}
          </p>
        ))}
      </div>
      <pre className="rail-term bubble">
        <code>
          {item.sample.map((line, index) => (
            <Line key={index} line={line} width={width} />
          ))}
        </code>
      </pre>
      <div className="rail-bench">
        {item.stats.map((stat) => (
          <p key={stat.key} className="rail-stat" data-ratio={stat.median}>
            <span className="rail-figure">
              <strong>{speedup(lang, stat.median)}</strong> {t.strip.faster} {t.strip.vs} {stat.peer}
            </span>
            <span className="rail-detail">
              {t.strip.scenario[stat.scenario]} · {fill(t.strip.median, { n: String(stat.repos) })}
            </span>
          </p>
        ))}
      </div>
      <p className="tool-links">
        <Link to={item.to}>{t.guide}</Link>
      </p>
    </>
  );
}

/** The tools and the layers under them as a rail beside one panel: the command with the lines its guide shows, a speedup only where the benchmark strip measured one, and a link to the guide. The panel keeps one height for every item, from the longest sample, the most speedups and every description stacked in one cell. */
export function ToolRail({ model, lang, t }: { model: RailModel; lang: Lang; t: Copy }) {
  const tabs = model.items.map((item) => ({ id: item.id, label: item.label, name: item.preview ? `${item.label} (${t.preview})` : item.label, badge: item.preview ? <span className={badge('planned')}>{t.preview}</span> : undefined }));
  const style = { '--rail-lines': model.lines, '--rail-rows': model.rows } as CSSProperties;
  return (
    <RailTabs label={t.label} tabs={tabs} style={style}>
      {(tab) => <Panel item={model.items.find((item) => item.id === tab.id)!} items={model.items} lang={lang} t={t} />}
    </RailTabs>
  );
}
