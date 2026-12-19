import type { Lang } from './i18n.ts';

export type CorpusEntry = { id: string; name: string; repo: string; description: Record<Lang, string> };

/** The public repositories the benchmarks run on: name, repository and one-line description; the commit each run pinned comes from the benchmark data. */
export const corpora: CorpusEntry[] = [
  { id: 'cobra', name: 'cobra', repo: 'https://github.com/spf13/cobra', description: { en: 'Library for building Go command-line apps', 'pt-br': 'Biblioteca para criar apps de linha de comando em Go' } },
  { id: 'etcd', name: 'etcd', repo: 'https://github.com/etcd-io/etcd', description: { en: 'Distributed key-value store behind Kubernetes', 'pt-br': 'Banco chave-valor distribuído usado pelo Kubernetes' } },
  { id: 'hugo', name: 'hugo', repo: 'https://github.com/gohugoio/hugo', description: { en: 'Static site generator', 'pt-br': 'Gerador de sites estáticos' } },
  { id: 'prometheus', name: 'prometheus', repo: 'https://github.com/prometheus/prometheus', description: { en: 'Monitoring system and time-series database', 'pt-br': 'Sistema de monitoramento e banco de séries temporais' } },
  { id: 'kubernetes', name: 'kubernetes', repo: 'https://github.com/kubernetes/kubernetes', description: { en: 'Container orchestrator, the largest corpus', 'pt-br': 'Orquestrador de contêineres, o maior corpus' } },
];

/** The registry id a benchmark corpus label names: drops the ", cores" note, a variant suffix and the legacy tool prefix (gvtest and gvfmt, old names of vxtest and vxfmt); an unknown name stays as written. */
export function canonicalCorpusId(label: string): string {
  const id = label.split(',')[0]!.trim();
  const legacy = id.match(/^gv(?:test|fmt)-([a-z0-9]+)(?:-[a-z]+)*$/);
  return legacy ? legacy[1]! : id.replace(/-[a-z]+$/, '');
}

/** A registry entry joined with the commit the benchmarks pinned, ready to render as a link. */
export type CorpusRef = CorpusEntry & { commit: string | null; size: string | null; files: number | null };

export type Refs = Record<string, CorpusRef>;

/** The registry entry an id or a free label such as "kubernetes, 4 cores" names, or undefined for a corpus that is not public. */
export function refOf(refs: Refs, id: string): CorpusRef | undefined {
  return refs[id] ?? refs[id.split(/[\s,]/)[0] ?? ''];
}

/** The repository at the pinned commit, so the numbers can be reproduced; the repository itself when no commit is pinned. */
export function corpusUrl(ref: Pick<CorpusRef, 'repo' | 'commit'>, commit: string | null = ref.commit): string {
  return commit ? `${ref.repo}/tree/${commit}` : ref.repo;
}

/** The tooltip text: description, commit and size. */
export function corpusTitle(ref: CorpusRef, lang: Lang, commit: string | null = ref.commit): string {
  const nf = new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR');
  const goFiles = lang === 'en' ? 'Go files' : 'arquivos Go';
  return [ref.description[lang], commit ? `commit ${commit.slice(0, 9)}` : null, ref.size, !ref.size && ref.files ? `${nf.format(ref.files)} ${goFiles}` : null].filter(Boolean).join(' · ');
}

export const opensInNewTab: Record<Lang, string> = { en: 'GitHub repository, opens in a new tab', 'pt-br': 'repositório no GitHub, abre em nova aba' };

export type Mention = string | { id: string; text: string };

/** Splits text around the corpus names it mentions; a name already in seen stays plain, unless the whole text is that name (a table label). Marks the linked names in seen. */
export function mentions(value: string, refs: Refs, seen: Set<string>, always = false): Mention[] {
  const name = new RegExp(`(?<![\\w/.@-])(${Object.keys(refs).join('|')})(?![\\w/-]|\\.\\w)`, 'gi');
  const out: Mention[] = [];
  let last = 0;
  for (const m of value.matchAll(name)) {
    const id = m[1]!.toLowerCase();
    if (seen.has(id) && !(always && value.trim().toLowerCase() === id)) continue;
    seen.add(id);
    if (m.index > last) out.push(value.slice(last, m.index));
    out.push({ id, text: m[0] });
    last = m.index + m[0].length;
  }
  if (last < value.length) out.push(value.slice(last));
  return out;
}
