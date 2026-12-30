import type { ReactNode } from 'react';
import { corpusTitle, corpusUrl, mentions, opensInNewTab, refOf, type Refs } from '@/lib/corpora';
import type { Lang } from '@/lib/i18n';
import { Button } from '@/kit/button';
import { Icon } from '@/kit/icon';
import './corpus-link.css';

type Props = { href: string; title: string; lang: Lang; children: ReactNode };

/** An external link to a benchmark corpus: new tab, noopener, an icon, and a visually hidden note for screen readers. */
export function CorpusAnchor({ href, title, lang, children }: Props) {
  return (
    <a className="corpus-link" href={href} title={title} target="_blank" rel="noopener noreferrer">
      {children}
      <Icon name="arrow-up-right" className="corpus-link-icon" />
      <span className="sr-only"> ({opensInNewTab[lang]})</span>
    </a>
  );
}

/** The name of a corpus linked to its repository at the pinned commit (or at the given one); plain text when the corpus is not a public repository. */
export function CorpusLink({ refs, id, lang, commit, children }: { refs: Refs; id: string; lang: Lang; commit?: string | null; children?: ReactNode }) {
  const ref = refOf(refs, id);
  if (!ref) return <>{children ?? id}</>;
  const at = commit === undefined ? ref.commit : commit;
  return (
    <CorpusAnchor href={corpusUrl(ref, at)} title={corpusTitle(ref, lang, at)} lang={lang}>
      {children ?? id}
    </CorpusAnchor>
  );
}

/** A sentence with the first mention of each corpus name linked. */
export function CorpusText({ refs, lang, text }: { refs: Refs; lang: Lang; text: string }) {
  return mentions(text, refs, new Set()).map((p, i) =>
    typeof p === 'string' ? p : (
      <CorpusLink key={i} refs={refs} id={p.id} lang={lang}>
        {p.text}
      </CorpusLink>
    ),
  );
}

/** An explicit link to the selected corpus: its name, the repository path at the pinned commit and an external-link icon. */
export function CorpusButton({ refs, id, lang, commit }: { refs: Refs; id: string; lang: Lang; commit?: string | null }) {
  const ref = refOf(refs, id);
  if (!ref) return null;
  const at = commit === undefined ? ref.commit : commit;
  return (
    <Button size="small" className="corpus-button" href={corpusUrl(ref, at)} title={corpusTitle(ref, lang, at)} target="_blank" rel="noopener noreferrer">
      <span className="corpus-button-name">{ref.name}</span>
      <Icon name="arrow-up-right" className="corpus-link-icon" />
      <span className="corpus-button-path">
        {ref.repo.replace('https://github.com/', 'github.com/')}
        {at ? `@${at.slice(0, 9)}` : ''}
      </span>
      <span className="sr-only"> ({opensInNewTab[lang]})</span>
    </Button>
  );
}
