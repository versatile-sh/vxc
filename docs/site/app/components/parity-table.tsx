import { Fragment } from 'react';
import { proven, type ParityVerdict } from '@/lib/bench-model';
import type { Refs } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import { CorpusLink } from './corpus-link';
import { badge } from '@/lib/skin';

type Copy = { tool: string; peer: string; on: string; proof: string; partial: string };

/** Each tool against the peers whose output it matches, from the verdicts of the benchmark data: only pairs whose same result is proven, with the repositories and the command that proves it. */
export function ParityTable({ verdicts, refs, lang, t }: { verdicts: ParityVerdict[]; refs: Refs; lang: Lang; t: Copy }) {
  const rows = verdicts.filter(proven);
  if (!rows.length) return null;
  return (
    <div className="parity-frame bubble">
      <table className="parity-table">
        <thead>
          <tr>
            <th scope="col">{t.tool}</th>
            <th scope="col">{t.peer}</th>
            <th scope="col">{t.on}</th>
            <th scope="col">{t.proof}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((v) => (
            <tr key={`${v.tool}-${v.peer}`}>
              <th scope="row">
                {v.tool}
                {v.status === 'partial' ? <span className={`${badge('planned')} parity-partial`}>{t.partial}</span> : null}
              </th>
              <td>
                {v.peer}
                {v.peerVersion ? <span className="parity-version">{v.peerVersion}</span> : null}
              </td>
              <td>
                {v.sameResult!.corpora.map((c, i) => (
                  <Fragment key={c}>
                    {i > 0 ? ', ' : null}
                    <CorpusLink refs={refs} id={c} lang={lang} />
                  </Fragment>
                ))}
              </td>
              <td>
                <code>{v.sameResult!.proof}</code>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
