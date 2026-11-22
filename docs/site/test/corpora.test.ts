import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { corpusRefs } from "../app/lib/bench";
import { canonicalCorpusId, corpora, corpusTitle, corpusUrl, mentions } from "../app/lib/corpora";
import { remarkCorpusLinks } from "../src/remark-corpus-links";

const dir = join(import.meta.dir, "../../benchmarks");
const refs = corpusRefs(dir);
const notPublic = new Set(["typescript", "GOROOT/src", "noop"]);

function named(value: unknown, into = new Set<string>()): Set<string> {
  if (Array.isArray(value)) for (const v of value) named(v, into);
  else if (value && typeof value === "object")
    for (const [k, v] of Object.entries(value)) {
      if (k === "corpus" && typeof v === "string") into.add(v);
      else if (k === "corpora" && Array.isArray(v)) for (const c of v) typeof c === "string" ? into.add(c) : c && typeof c === "object" && "id" in c ? into.add(String(c.id)) : null;
      else named(v, into);
    }
  return into;
}

test("every corpus the benchmark data names has a registry entry with a pinned commit", () => {
  const history = readFileSync(join(dir, "history.jsonl"), "utf8").split("\n").filter(Boolean).map((l) => JSON.parse(l) as { corpus: string });
  const ids = named([JSON.parse(readFileSync(join(dir, "src/data.json"), "utf8")), history]);
  const base = [...ids].map((id) => canonicalCorpusId(id)).filter((id) => !notPublic.has(id));
  expect(base.length).toBeGreaterThan(4);
  for (const id of new Set(base)) expect(corpora.map((c) => c.id), `${id} is not in the corpus registry`).toContain(id);
  for (const c of corpora) {
    expect(refs[c.id]!.commit, `${c.id} has no pinned commit`).toBeTruthy();
    expect(c.description.en && c.description["pt-br"]).toBeTruthy();
  }
});

test("a corpus links to its repository at the longest pinned commit, with description, commit and size in the tooltip", () => {
  const k = refs.kubernetes!;
  expect(corpusUrl(k)).toBe(`https://github.com/kubernetes/kubernetes/tree/${k.commit}`);
  expect(k.commit!.length).toBeGreaterThanOrEqual(10);
  expect(corpusTitle(refs.cobra!, "pt-br")).toContain("Biblioteca para criar apps de linha de comando em Go");
  expect(corpusTitle(refs.cobra!, "en")).toMatch(/commit adbc88139 · 36 files · 17k lines$/);
});

test("mentions links a name once, ignores import paths and suffixed names, and keeps table labels", () => {
  const seen = new Set<string>();
  expect(mentions("etcd and etcd; go.etcd.io/etcd, etcd-small, k8s.io/kubernetes", refs, seen)).toEqual([{ id: "etcd", text: "etcd" }, " and etcd; go.etcd.io/etcd, etcd-small, k8s.io/kubernetes"]);
  expect(mentions("etcd", refs, seen, true)).toEqual([{ id: "etcd", text: "etcd" }]);
});

test("the remark plugin links the first mention per section, every table label, and nothing in code, links or headings", () => {
  const text = (value: string) => ({ type: "text", value });
  const tree = {
    type: "root",
    children: [
      { type: "paragraph", children: [text("cobra and cobra, then "), { type: "inlineCode", value: "hugo" }, { type: "link", url: "x", children: [text("prometheus")] }] },
      { type: "table", children: [{ type: "tableRow", children: [{ type: "tableCell", children: [text("cobra")] }, { type: "tableCell", children: [text("cobra")] }] }] },
      { type: "heading", depth: 2, children: [text("hugo")] },
      { type: "paragraph", children: [text("cobra again")] },
    ],
  };
  remarkCorpusLinks(refs)()(tree as never, { path: "a.pt-br.mdx" });
  const flat = JSON.stringify(tree);
  const links = [...flat.matchAll(/"name":"CorpusLink"/g)].length;
  expect(links).toBe(1 + 2 + 1);
  expect(flat).toContain('"name":"lang","value":"pt-br"');
  expect(flat).toContain(`/tree/${refs.cobra!.commit}`);
  expect(flat).not.toContain("prometheus/prometheus");
});
