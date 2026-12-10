import { Band } from '@/components/band';
import type { Lang } from '@/lib/i18n';
import { ui } from '@/lib/ui';

/** Where a person or a team sponsors vxc. */
export const sponsorUrl = 'https://ko-fi.com/versatile_sh';
const SLOTS = 5;

/** The band of sponsor logos, with an open slot in each cell that asks to become one. */
export function SponsorWall({ lang }: { lang: Lang }) {
  const t = ui[lang].sponsor;
  return (
    <Band id="wall" labelledBy="wall-title">
      <div className="band-head">
        <h2 id="wall-title" className="headline">
          {t.wall}
        </h2>
        <p className="lead">{t.empty}</p>
      </div>
      <ul className="cells sponsor-wall">
        {Array.from({ length: SLOTS }, (_, index) => (
          <li key={index} className="cell">
            <a className="sponsor-slot" href={sponsorUrl} target="_blank" rel="noopener noreferrer">
              <strong aria-hidden="true">?</strong>
              <span>{t.slot}</span>
              <span className="sr-only"> ({ui[lang].resources.external})</span>
            </a>
          </li>
        ))}
      </ul>
    </Band>
  );
}
