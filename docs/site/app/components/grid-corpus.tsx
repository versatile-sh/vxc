import type { Bench } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { CorpusLink } from './corpus-link';

/** The display name of a corpus. */
export const corpusName = (id: string, bench: Bench) => bench.corpora.find((c) => c.id === id)?.name ?? id;

/** The name of a corpus of the grid, linked unless `plain`. */
export function CorpusName({ id, bench, lang, plain = false }: { id: string; bench: Bench; lang: Lang; plain?: boolean }) {
  const name = corpusName(id, bench);
  return plain ? <>{name}</> : <CorpusLink refs={bench.refs} id={id} lang={lang}>{name}</CorpusLink>;
}

