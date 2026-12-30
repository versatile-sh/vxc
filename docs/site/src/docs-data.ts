/** Tests MDX tag prefixes for the data the page's components consume. */
export function needsData(text: string, kind?: 'bench' | 'grid' | 'acceptance'): boolean {
  if (!kind) return needsData(text, 'bench') || needsData(text, 'acceptance');
  if (kind === 'acceptance') return text.includes('<Acceptance');
  if (kind === 'grid') return text.includes('<BenchGrid');
  return needsData(text, 'grid') || text.includes('<ToolBenchmarks') || text.includes('<UseCases') || text.includes('<ProvenPairs');
}

const reloadKey = (version: string) => `vxc:docs-reload:${version}`;

/** Allow another recovery after a successful navigation or document load. */
export function clearDocsReload(version: string) {
  try {
    window.sessionStorage.removeItem(reloadKey(version));
  } catch {}
}

function recoveryUrl(url: string) {
  const pending = window.__reactRouterDataRouter?.state.navigation.location;
  if (!pending?.hash) return url;
  const request = new URL(url);
  if (request.pathname !== pending.pathname || request.search !== pending.search) return url;
  request.hash = pending.hash;
  return request.href;
}

/** Retry one failed chunk import per manifest version until a docs page loads. */
export function reloadOnce(url: string, version: string): boolean {
  const key = reloadKey(version);
  try {
    if (window.sessionStorage.getItem(key) !== null) return false;
    window.sessionStorage.setItem(key, '1');
  } catch {
    return false;
  }
  window.location.assign(url);
  return true;
}

type Results = { bench: unknown; grid: unknown; acceptance: unknown };

type Navigation<Page, Data extends Results> = {
  url: string;
  version: string;
  signal: AbortSignal;
  pageData: Page;
  results: (() => Promise<Data>) | undefined;
  preload: () => Promise<void>;
};

/** Load the page module alongside the build-time results it shows, both from content-hashed chunks. */
export async function resolveDocsData<Page, Data extends Results>({ url, version, signal, pageData, results, preload }: Navigation<Page, Data>) {
  signal.throwIfAborted();
  const recover = <T,>(chunk: Promise<T>) =>
    chunk.catch((error): Promise<T> => {
      signal.throwIfAborted();
      if (reloadOnce(recoveryUrl(url), version)) return new Promise<never>(() => {});
      throw error;
    });
  const ready = recover(preload());
  const result = results
    ? recover(results()).then((data) => ({ ...pageData, ...data }))
    : Promise.resolve({ ...pageData, bench: null, grid: null, acceptance: null });
  const [page, data] = await Promise.allSettled([ready, result]);
  signal.throwIfAborted();
  if (page.status === 'rejected') throw page.reason;
  if (data.status === 'rejected') throw data.reason;
  clearDocsReload(version);
  return data.value;
}
