import { Link } from 'react-router';
import { ArrowRight } from 'lucide-react';
import type { Lang } from '@/lib/i18n';
import type { RaceTab } from '@/lib/race-model';
import { RaceChart, RaceTable } from './hero-race';

type Props = {
  id: string;
  name: string;
  what: string;
  badge?: string;
  points: string[];
  commands: string[];
  guide: { label: string; to: string };
  bench?: { label: string; to: string };
  chart?: { tab: RaceTab; title: string; unit: string; lang: Lang };
};

/** One tool beside its facts and, when it has a recorded run, the chart of that run. */
export function ToolSpotlight({ id, name, what, badge, points, commands, guide, bench, chart }: Props) {
  return (
    <article id={`spotlight-${id}`} className="kit-tile spotlight">
      <div className="kit-card">
        <h3 className="kit-name">
          {name}
          {badge ? <span className="spotlight-badge">{badge}</span> : null}
        </h3>
        <p className="kit-what">{what}</p>
        <ul className="spotlight-points">
          {points.map((point) => (
            <li key={point}>{point}</li>
          ))}
        </ul>
        <pre className="kit-term">
          <code>
            {commands.map((c) => (
              <span key={c} className="kit-line">
                <span className="prompt">$ </span>
                {c}
              </span>
            ))}
          </code>
        </pre>
        <p className="kit-links">
          <Link to={guide.to}>{guide.label}</Link>
          {bench ? (
            <Link to={bench.to} className="kit-bench">
              {bench.label}
              <ArrowRight aria-hidden="true" />
            </Link>
          ) : null}
        </p>
      </div>
      {chart ? (
        <figure className="kit-fig">
          <figcaption>
            <span className="race-title">{chart.title}</span>
            <span className="race-unit">{chart.unit}</span>
          </figcaption>
          <RaceChart tab={chart.tab} metric="cpu" lang={chart.lang} />
          <RaceTable tab={chart.tab} lang={chart.lang} caption={`${chart.title} · ${chart.unit}`} />
        </figure>
      ) : null}
    </article>
  );
}
