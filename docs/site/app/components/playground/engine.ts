import { useSyncExternalStore } from 'react';

export type FormatOptions = { simplify: boolean; fumpt: boolean; imports: boolean };
export type FormatResult = { out: string; err: string; line: number; col: number };
export type Finding = { rule: string; message: string; line: number; col: number };
export type LintResult = { findings: Finding[]; err: string; line: number; col: number };
export type RuleInfo = { name: string; category: string; summary: string; url: string; default: boolean };

type Api = {
  format(src: string, options: string): string;
  lint(src: string, rules: string): string;
  rules(): string;
};

export type Engine = {
  rules: RuleInfo[];
  format(src: string, options: FormatOptions): FormatResult;
  lint(src: string, rules: string[]): LintResult;
};

const base = '/playground';

function inject(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.onload = () => resolve();
    script.onerror = () => reject(new Error(`could not load ${src}`));
    document.head.append(script);
  });
}

async function instantiate(go: Go): Promise<WebAssembly.Instance> {
  const url = `${base}/vxc.wasm`;
  try {
    return (await WebAssembly.instantiateStreaming(fetch(url), go.importObject)).instance;
  } catch {
    const response = await fetch(url);
    if (!response.ok) throw new Error(`could not load ${url}`);
    return (await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject)).instance;
  }
}

let loading: Promise<Engine> | undefined;

/** Loads the shim and the WebAssembly build once, the first time the playground opens. */
export function loadEngine(): Promise<Engine> {
  loading ??= (async () => {
    await inject(`${base}/wasm_exec.js`);
    const go = new Go();
    const instance = await instantiate(go);
    void go.run(instance);
    const api = (globalThis as unknown as { vxc: Api }).vxc;
    return {
      rules: JSON.parse(api.rules()) as RuleInfo[],
      format: (src, options) => JSON.parse(api.format(src, JSON.stringify(options))) as FormatResult,
      lint: (src, rules) => JSON.parse(api.lint(src, JSON.stringify(rules))) as LintResult,
    };
  })();
  loading.catch(() => {
    loading = undefined;
  });
  return loading;
}

type Loaded = { engine?: Engine; failed: boolean };

const waiting: Loaded = { failed: false };
let loaded: Loaded = waiting;
const listeners = new Set<() => void>();

function publish(next: Loaded) {
  loaded = next;
  for (const listener of listeners) listener();
}

/** Loads the engine, or tries again after a failure. */
export function startEngine(): void {
  publish(loaded.engine ? loaded : waiting);
  void loadEngine().then(
    (engine) => publish({ engine, failed: false }),
    () => publish({ failed: true }),
  );
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  if (!loaded.engine) startEngine();
  return () => void listeners.delete(listener);
}

/** The engine once it has loaded; the first component that asks starts the download. */
export function useEngine(): Loaded {
  return useSyncExternalStore(subscribe, () => loaded, () => waiting);
}
