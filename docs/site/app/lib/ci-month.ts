import { hiddenTools } from '../../src/visibility';

const hidden = new RegExp(`\\b(${hiddenTools.join('|')})\\b`, 'i');

type Shown = { why: string; why_pt: string; scenario: string[] | null };

function withoutHidden(text: string): string {
  return text
    .split(/;\s*/)
    .filter((part) => !hidden.test(part))
    .join('; ');
}

/** A line of the CI month data without the scenario ids and clauses that name a tool that is not shown yet. */
export function shownLine<T extends Shown>(line: T): T {
  return {
    ...line,
    why: withoutHidden(line.why),
    why_pt: withoutHidden(line.why_pt),
    scenario: line.scenario?.some((id) => hidden.test(id.replace(/-/g, ' '))) ? null : line.scenario,
  };
}
