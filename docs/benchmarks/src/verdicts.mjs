/** Builds the verdict scorecards from verdict-spec.json, history.jsonl and data.json, counting only current records (current.mjs): writes current.json, data.json `verdicts` and `verdictBacklog`, the Verdicts
 * and 10x floor sections of results.md, the floor line of README.md and the targets section of methodology.md. `--check` fails when any is stale;
 * `--floor` lists every scenario below the floor or unmeasured and exits 1 when any is; `--floor --report` prints the counts and exits 0. */
import { currentness, shallowError } from "./current.mjs";
import { readRecords } from "./records.mjs";
import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const bench = join(here, "..");
const root = join(bench, "..", "..");
const noHistory = shallowError(root);
if (noHistory && !(process.argv.includes("--floor") && process.argv.includes("--report"))) {
  console.error(`verdicts.mjs ${noHistory}`);
  process.exit(1);
}
const spec = JSON.parse(readFileSync(join(here, "verdict-spec.json"), "utf8"));
const dataText = readFileSync(join(here, "data.json"), "utf8");
const data = JSON.parse(dataText);
const history = readRecords(join(bench, "history.jsonl"));
const r2 = (x) => (x == null || !Number.isFinite(x) ? null : Math.round(x * 100) / 100);
const name = (t) => spec.names[t] ?? t;
const COARSE_CPU_S = 0.05;
const FLOOR = spec.floor.min_ratio;
const field = { wall: "median_s", cpu: "cpu_s", rss: "rss_mb", instructions: "instructions" };
const red = [];
const met = [];
const unmeasured = [];
const stale = [];
const judgeRecord = currentness({ spec });
const now = (r) => judgeRecord(r).current;
const whyStale = (...rs) => rs.map((r) => (now(r) ? null : `${r.tool} ${r.id}: ${judgeRecord(r).why}`)).filter(Boolean).join("; ");

const bounded = [];
const info = [];
const rssKind = { idle: "rss above idle", self: "rss (own process)" };
const rssOf = (r, kind) => (kind === "self" ? (r.self_rss_mb ?? null) : r.rss_mb != null && r.idle_rss_mb != null ? r.rss_mb - r.idle_rss_mb : null);
const boundedBy = (scenario, corpus, mode) =>
  (spec.floor.bounded ?? []).find((b) => new RegExp(b.scenario).test(scenario ?? "") && (!b.mode || b.mode === mode) && (!b.sizes || b.sizes.includes(spec.sizes[corpus])));

function measureOf(metric, ours, peer, def) {
  if (metric !== "rss") return { metric, a: ours[field[metric]], b: peer[field[metric]] };
  const kind = def?.rss ?? "idle";
  return { metric: rssKind[kind], a: rssOf(ours, kind), b: rssOf(peer, kind), raw: ours.rss_mb && peer.rss_mb ? r2(peer.rss_mb / ours.rss_mb) : null };
}

function judge(pair, corpus, mode, ours, peer, scenario = null) {
  const def = scenario ? scenarioById.get(scenario) : null;
  if (def?.floor === false) return info.push({ pair, corpus, mode, scenario, why: def.floor_why ?? "kept as information" });
  const b0 = boundedBy(scenario, corpus, mode);
  if (b0) return bounded.push({ pair, corpus, mode, scenario, why: b0.why });
  if (def?.judge === "distribution") {
    const d = ours.distribution;
    if (!d) return unmeasured.push({ pair, corpus, mode, metric: "p50 over commits", scenario });
    const x = d.p50;
    (x < FLOOR ? red : met).push({ pair, corpus, mode, metric: `p50 over ${d.n} commits (p90 ${r2(d.p90)}x)`, x: r2(x), gap: x < FLOOR ? r2(FLOOR / x) : null, scenario });
    for (const c of d.bounded ?? []) bounded.push({ pair, corpus: `${corpus}@${c.commit}`, mode, scenario, why: `s = ${c.s}: the change runs ${Math.round(c.s * 100)}% of the peer's test CPU, so R <= 1/s` });
    return;
  }
  for (const m of spec.floor.metrics) {
    const { metric, a, b, raw } = measureOf(m, ours, peer, def);
    if (a == null || b == null) {
      if (m !== "instructions") unmeasured.push({ pair, corpus, mode, metric, scenario });
      continue;
    }
    const x = a > 0 ? b / a : Infinity;
    const rawNote = raw == null ? {} : { raw };
    if (x < FLOOR) red.push({ pair, corpus, mode, metric, x: r2(x), gap: r2(FLOOR / x), coarse: m === "cpu" && a < COARSE_CPU_S, scenario, ...rawNote });
    else met.push({ pair, corpus, mode, metric, x: r2(x), scenario, ...rawNote });
  }
}

const completeness = Object.fromEntries(Object.values(data.market).flatMap((m) => (m.completeness ?? []).map((c) => [c.feature, c.status])));
function features(list, side) {
  for (const f of list) {
    const status = completeness[f];
    if (status === undefined) continue;
    const done = /^Done/.test(status);
    if (side === "more" && !done) throw new Error(`verdict-spec: "${f}" is listed as more but its status is "${status}"`);
    if (side === "less" && done) throw new Error(`verdict-spec: "${f}" is listed as less but its status is "${status}"`);
  }
  return list;
}

function pairs(match, mode) {
  const prefix = match[mode];
  if (match.warm !== undefined && prefix === undefined) return [];
  return history
    .filter((h) => h.session === match.session && h.tool === match.ours && h.mode === mode && h.baseline_tool === match.peer && (!prefix || h.note.startsWith(prefix)))
    .map((ours) => {
      const peer = history.find((h) => h.session === ours.session && h.tool === match.peer && h.corpus === ours.corpus && h.mode === mode && h.note === ours.note);
      if (!peer) throw new Error(`history: no ${match.peer} row for ${ours.session} ${ours.corpus} ${mode}`);
      const x = peer.median_s / ours.median_s;
      if (Math.abs(x / ours.ratio - 1) > 0.01) throw new Error(`history: ${ours.session} ${ours.corpus} ${mode}: stored ratio ${ours.ratio} but medians give ${x}`);
      return { ours, peer };
    });
}

const range = (xs) => (xs.length ? { lo: r2(Math.min(...xs)), hi: r2(Math.max(...xs)), corpora: xs.length } : null);
const scopeOf = (s) => (s === "all" ? Object.keys(spec.sizes) : Object.keys(spec.sizes).filter((c) => s.split(",").includes(spec.sizes[c])));

function scenarios(dir) {
  const d = join(root, "bench", "conformance", "scenarios", dir);
  if (!existsSync(d)) return null;
  const walk = (p) => (statSync(p).isDirectory() ? readdirSync(p).flatMap((f) => walk(join(p, f))) : p.endsWith(".txtar") ? [p] : []);
  return walk(d).length;
}

const scenarioList = JSON.parse(readFileSync(join(bench, "scenarios.json"), "utf8")).scenarios;
const scenarioById = new Map(scenarioList.map((s) => [s.id, s]));
const latest = new Map(history.filter((h) => h.scenario).map((h) => [h.scenario, h]));
const recorded = new Set();
for (const s of scenarioList.filter((s) => s.baseline)) {
  const ours = latest.get(s.id);
  const peer = latest.get(s.baseline);
  const label = `${name(s.tool)} vs ${name(scenarioById.get(s.baseline).tool)}`;
  if (ours && peer && now(ours) && now(peer)) {
    judge(label, s.corpus, s.mode, ours, peer, s.id);
    recorded.add(`${label}|${s.corpus}|${s.mode}`);
  } else if (ours && peer) {
    stale.push({ pair: label, corpus: s.corpus, mode: s.mode, scenario: s.id, why: whyStale(ours, peer) });
    recorded.add(`${label}|${s.corpus}|${s.mode}`);
  } else unmeasured.push({ pair: label, corpus: s.corpus, mode: s.mode, metric: null, scenario: s.id });
}

const backlog = [];
const verdicts = spec.pairs.map((p) => {
  const label = `${p.tool} vs ${p.peer}`;
  const split = (mode) => {
    const all = p.match ? pairs(p.match, mode) : [];
    for (const x of all) if (!(now(x.ours) && now(x.peer)) && !recorded.has(`${label}|${x.ours.corpus}|${mode}`)) stale.push({ pair: label, corpus: x.ours.corpus, mode, scenario: null, why: whyStale(x.ours, x.peer) });
    return all.filter((x) => now(x.ours) && now(x.peer));
  };
  const everRecorded = p.match ? ["warm", "cold", "rerun"].some((m) => pairs(p.match, m).length) : false;
  const warm = split("warm");
  const cold = split("cold");
  const rerun = split("rerun");
  const corpora = [...new Set([...warm, ...cold].map((x) => x.ours.corpus))];
  const perCorpus = corpora.map((c) => {
    const w = warm.find((x) => x.ours.corpus === c);
    const k = cold.find((x) => x.ours.corpus === c);
    const side = (x) => x && { ours: x.ours.median_s, peer: x.peer.median_s, x: r2(x.peer.median_s / x.ours.median_s), ci95: x.ours.ratio_ci95, p: x.ours.p_value ?? null, runs: x.ours.runs };
    const base = w ?? k;
    const cpuOk = base.ours.cpu_s != null && base.peer.cpu_s != null;
    const ramOk = base.ours.rss_mb != null && base.peer.rss_mb != null;
    return {
      corpus: c,
      size: spec.sizes[c] ?? null,
      findings: base.ours.findings,
      warm: side(w),
      cold: side(k),
      cpu: cpuOk ? { mode: base.ours.mode, ours: base.ours.cpu_s, peer: base.peer.cpu_s, x: r2(base.peer.cpu_s / base.ours.cpu_s), coarse: base.ours.cpu_s < COARSE_CPU_S } : null,
      ram: ramOk ? { mode: base.ours.mode, ours: r2(base.ours.rss_mb), peer: r2(base.peer.rss_mb), x: r2(base.peer.rss_mb / base.ours.rss_mb) } : null,
    };
  });
  const xs = (k) => perCorpus.map((c) => c[k]?.x).filter((x) => x != null);
  const cis = perCorpus.map((c) => c.warm?.ci95).filter(Boolean);
  const ps = perCorpus.map((c) => c.warm?.p).filter((x) => x != null);
  const versions = [...new Set([...warm, ...cold].map((x) => (x.peer.tool_version.match(/\d+\.\d+(\.\d+)?/) ?? [x.peer.tool_version])[0]))];
  const parity = p.parity ? data.parity.filter((q) => q.reference === p.parity) : [];
  const counts = parity.length
    ? Object.entries(Object.groupBy(parity, (q) => q.corpus)).map(([corpus, qs]) => ({ corpus, ours: qs.reduce((n, q) => n + q.vxlint, 0), peer: qs.reduce((n, q) => n + q.vlint, 0) }))
    : null;
  const before = (mode) => (p.match && !warm.length ? pairs(p.match, mode) : []);
  const ratios = (list, f) => list.map((x) => (f(x.ours) != null && f(x.peer) != null ? f(x.peer) / f(x.ours) : null)).filter((x) => x != null).map(r2);
  const oldPairs = ["warm", "cold", "rerun"].map(before);
  const earlier = oldPairs.some((l) => l.length)
    ? {
        session: p.match.session,
        date: oldPairs.flat()[0].ours.date,
        warm: range(ratios(oldPairs[0], (r) => r.median_s)),
        cold: range(ratios(oldPairs[1], (r) => r.median_s)),
        rerun: range(ratios(oldPairs[2], (r) => r.median_s)),
        cpu: range(ratios(oldPairs[0], (r) => r.cpu_s)),
        ram: range(ratios(oldPairs[0], (r) => r.rss_mb)),
      }
    : null;
  const proven = Boolean(p.proof);
  const timed = warm.length > 0;
  const status = proven && timed ? "measured" : !timed && everRecorded ? "re-measuring" : proven || timed ? "partial" : "pending";
  const metric = { warm: xs("warm"), cold: xs("cold"), cpu: xs("cpu"), ram: xs("ram"), rerun: rerun.map((x) => r2(x.peer.median_s / x.ours.median_s)) };
  const targets = p.targets.map((t) => {
    const inScope = new Set(scopeOf(t.scope));
    const got = t.metric === "rerun" ? metric.rerun : perCorpus.filter((c) => inScope.has(c.corpus)).map((c) => c[t.metric]?.x).filter((x) => x != null);
    const lo = got.length ? Math.min(...got) : null;
    return { metric: t.metric, min: t.min, scope: t.scope, blocker: Boolean(t.blocker), measured: r2(lo), corpora: got.length, met: lo == null ? null : lo >= t.min, gap: lo == null || lo >= t.min ? null : r2(t.min / lo), why: t.why };
  });
  for (const [mode, list] of [["warm", warm], ["cold", cold], ["rerun", rerun]]) for (const x of list) if (!recorded.has(`${label}|${x.ours.corpus}|${mode}`)) judge(label, x.ours.corpus, mode, x.ours, x.peer);
  if (!everRecorded) unmeasured.push({ pair: label, corpus: null, mode: null, metric: null, scenario: null });
  const floor = { min: FLOOR, red: 0, stale: 0, unmeasured: 0 };
  for (const c of perCorpus) {
    for (const mode of ["warm", "cold"]) {
      const s = c[mode];
      if (!s) continue;
      const pair = (mode === "warm" ? warm : cold).find((x) => x.ours.corpus === c.corpus);
      if (pair.ours.cpu_s == null || pair.peer.cpu_s == null) backlog.push({ pair: label, corpus: c.corpus, mode, missing: "cpu_s" });
      if (pair.ours.rss_mb == null || pair.peer.rss_mb == null) backlog.push({ pair: label, corpus: c.corpus, mode, missing: "rss_mb" });
      if (s.p == null && (s.runs ?? 0) >= 5) backlog.push({ pair: label, corpus: c.corpus, mode, missing: "p_value" });
    }
    if (c.cpu?.coarse) backlog.push({ pair: label, corpus: c.corpus, mode: c.cpu.mode, missing: `cpu_s resolution: ${c.cpu.ours} s is under ${COARSE_CPU_S} s, CPU ratio is coarse` });
  }
  if (!timed) backlog.push({ pair: label, corpus: null, mode: null, missing: proven ? "timing of the proven equal work" : "parity proof and timing" });
  return {
    tool: p.tool,
    peer: p.peer,
    peerVersion: versions.length ? versions.join(", ") : (p.peerVersion ?? null),
    work: p.work,
    status,
    sameResult: { proof: p.proof ?? null, corpora: counts ? counts.filter((c) => c.ours === c.peer).map((c) => c.corpus) : (p.proofCorpora ?? null), counts, conformanceScenarios: scenarios(p.tool.split(" ")[0]) },
    more: features(p.more, "more"),
    less: features(p.less, "less"),
    speed: { warm: range(metric.warm), cold: range(metric.cold), rerun: range(metric.rerun), ci95: cis.length ? { lo: r2(Math.min(...cis.map((c) => c[0]))), hi: r2(Math.max(...cis.map((c) => c[1]))) } : null, p: ps.length ? Math.max(...ps) : null },
    cpu: range(metric.cpu),
    ram: range(metric.ram),
    earlier,
    cost: null,
    targets,
    floor,
    roadmap: p.roadmap ?? null,
    perCorpus,
  };
});

for (const h of history.filter((h) => h.baseline_tool && h.ratio != null)) {
  const peer = history.find((x) => x.session === h.session && x.tool === h.baseline_tool && x.corpus === h.corpus && x.mode === h.mode && x.note === h.note);
  if (!peer) continue;
  if (h.cpu_s == null || peer.cpu_s == null) {
    const key = { pair: `${name(h.tool)} vs ${name(h.baseline_tool)}`, corpus: h.corpus, mode: h.mode, missing: "cpu_s", session: h.session };
    if (!backlog.some((b) => b.pair === key.pair && b.corpus === key.corpus && b.mode === key.mode && b.missing === "cpu_s")) backlog.push(key);
  }
}

for (const v of verdicts) {
  const label = `${v.tool} vs ${v.peer}`;
  v.floor.red = red.filter((r) => r.pair === label).length;
  v.floor.stale = stale.filter((u) => u.pair === label).length;
  v.floor.unmeasured = unmeasured.filter((u) => u.pair === label).length;
}

const n1 = (x) => (x >= 100 ? Math.round(x).toLocaleString("en-US") : x.toFixed(1));
const fx = (r) => (r ? (n1(r.lo) === n1(r.hi) ? `${n1(r.lo)}x` : `${n1(r.lo)}-${n1(r.hi)}x`) : "");
const sizes = (s) => (s === "all" ? "every corpus" : `${s.replace(",", " and ")} corpora`);
const targetCell = (v) =>
  v.targets.length
    ? v.targets.map((t) => `${t.metric} >= ${t.min}x${t.blocker ? " (blocker)" : ""}: ${t.met == null ? "unmeasured" : t.met ? "met" : `not met, ${n1(t.measured)}x, gap ${n1(t.gap)}x`}`).join("; ")
    : v.roadmap ? "roadmap" : "none set";
const rank = { measured: 0, partial: 1, "re-measuring": 2, pending: 3 };
const ordered = [...verdicts].sort((a, b) => rank[a.status] - rank[b.status] || (b.speed.warm?.hi ?? 0) - (a.speed.warm?.hi ?? 0));
const same = (v) => (v.sameResult.proof ? `yes, ${v.sameResult.corpora.length} corpora` : "not proven");
const cell = (s) => String(s).replace(/\|/g, "\\|");

const results = [
  "## Verdicts",
  "",
  "One line per vxc tool and peer doing the same work: whether the result is the same, then the ratios of the peer over vxc (time, CPU time, peak memory) as the range over the measured corpora. A ratio appears only where the same result was proven before timing; `pending`, `partial` and `re-measuring` rows carry none: a ratio comes only from records of the current binary and the current peer version, and a pair whose newest records are older is `re-measuring` until it is recorded again ([methodology.md](methodology.md#now-only)). Generated by `node docs/benchmarks/src/verdicts.mjs` from `history.jsonl`, the parity data and `src/verdict-spec.json`; the targets and their reasons are in [methodology.md](methodology.md#verdict-targets).",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Tool | Peer | Same result | Warm | Cold | CPU | Memory | Cost per 1,000 PRs | Target | Status |",
  "|---|---|---|---|---|---|---|---|---|---|",
  ...ordered.map((v) => `| ${cell(v.tool)} | ${cell(v.peer)}${v.peerVersion ? ` ${cell(v.peerVersion)}` : ""} | ${same(v)} | ${fx(v.speed.warm)} | ${fx(v.speed.cold)} | ${fx(v.cpu)} | ${fx(v.ram)} | ${v.cost ? "" : "not priced yet"} | ${cell(targetCell(v))} | ${v.status} |`),
  "",
  ...ordered
    .filter((v) => v.status !== "pending")
    .flatMap((v) => [
      `**${v.tool} vs ${v.peer}.** ${v.status === "measured" ? `Does the same work as ${v.peer} (${v.work}) with the same result on ${v.sameResult.corpora.join(", ")}; ${fx(v.speed.warm)} faster warm${v.speed.cold ? `, ${fx(v.speed.cold)} cold` : ""}, ${fx(v.cpu)} less CPU, ${fx(v.ram)} less memory.` : v.status === "re-measuring" ? `Its records are of an older binary or peer version, so it shows no ratio until it is recorded again on the current one.` : `Same result proven (${v.work}); not timed as equal work yet.`}${v.more.length ? ` More: ${v.more.join("; ")}.` : ""}${v.less.length ? ` Less: ${v.less.join("; ")}.` : ""}`,
      "",
    ]),
  "CPU ratios below 0.05 s of vxc CPU time are coarse: the clock that records them ticks at 10 ms. Cost stays empty until the use-case economics are merged.",
  "",
].join("\n");

const backlogSection = [
  "## Measurement backlog",
  "",
  "Generated with the verdicts: every measured pair whose CPU time, peak memory or p-value was not recorded, and every verdict still without timing.",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Missing |",
  "|---|---|---|---|",
  ...backlog.map((b) => `| ${cell(b.pair)} | ${b.corpus ?? "all"} | ${b.mode ?? "all"} | ${cell(b.missing)} |`),
  "",
].join("\n");

const redBy = Object.entries(Object.groupBy(red, (r) => r.pair.split(" vs ")[0])).map(([t, rs]) => `${t} ${rs.length}`).join(", ");
const unmeasuredPairs = [...new Set(unmeasured.map((u) => u.pair))];
const stalePairs = [...new Set(stale.map((u) => u.pair))];
const floorLine = `vxc's target: at least ${FLOOR}x against every peer in every scenario, on wall time, CPU time, peak memory and, where recorded, instructions. Only records of the current binary count: ${met.length} scenario metrics met, ${red.length} below ${FLOOR}x (${redBy || "none"}), ${stale.length} stale (recorded on an older binary or peer, re-measuring) across ${stalePairs.length} pairs and ${unmeasured.length} unmeasured across ${unmeasuredPairs.length} pairs; [every row with its gap](docs/benchmarks/results.md#the-10x-floor).`;
const floorSection = [
  "## The 10x floor",
  "",
  `${spec.floor.why} Each row below is one peer, corpus, scenario and metric where the ratio of the peer over vxc is under ${FLOOR}x; the gap is ${FLOOR}x over the ratio. A row counts only when both records were taken on the current binary and the current peer version; any other is stale, listed with the reason, and counts as unmeasured, never as met or below. \`mise run bench:verdict\` exits non-zero while any row is below, stale or unmeasured. CPU ratios marked coarse rest on under ${COARSE_CPU_S} s of vxc CPU time. Generated by \`node docs/benchmarks/src/verdicts.mjs\`.`,
  "",
  `${met.length} met, ${red.length} below ${FLOOR}x, ${stale.length} stale, ${unmeasured.length} unmeasured.`,
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Metric | Ratio | Gap to 10x |",
  "|---|---|---|---|---|---|",
  ...red.map((r) => `| ${cell(r.pair)} | ${r.corpus} | ${r.scenario ?? r.mode} | ${r.metric}${r.coarse ? " (coarse)" : ""}${r.raw != null ? ` (raw RSS ${n1(r.raw)}x)` : ""} | ${n1(r.x)}x | ${n1(r.gap)}x |`),
  "",
  "Unmeasured:",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Metric |",
  "|---|---|---|---|",
  ...unmeasured.map((u) => `| ${cell(u.pair)} | ${u.corpus ?? "all"} | ${u.scenario ?? u.mode ?? "all"} | ${u.metric ?? "all"} |`),
  "",
  "Bounded (the design decisions I4 and I5 of the path-to-100x spec: listed with the arithmetic, not judged):",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Why |",
  "|---|---|---|---|",
  ...bounded.map((u) => `| ${cell(u.pair)} | ${u.corpus} | ${u.scenario ?? u.mode} | ${cell(u.why)} |`),
  "",
  "Information only (not judged by the floor):",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Why |",
  "|---|---|---|---|",
  ...info.map((u) => `| ${cell(u.pair)} | ${u.corpus} | ${u.scenario ?? u.mode} | ${cell(u.why)} |`),
  "",
  "Stale (recorded on an older binary or peer version; re-measuring):",
  "",
  "<!-- generated: verdicts.mjs -->",
  "| Pair | Corpus | Scenario | Why |",
  "|---|---|---|---|",
  ...stale.map((u) => `| ${cell(u.pair)} | ${u.corpus ?? "all"} | ${u.scenario ?? u.mode ?? "all"} | ${cell(u.why)} |`),
  "",
].join("\n");

const method = [
  "## Verdict targets",
  "",
  "Each verdict carries targets next to its measurement. A target is met when the lowest ratio over the corpora in its scope reaches it; the gap is the target over that lowest ratio. Corpus sizes: cobra small; etcd, prometheus and hugo medium; kubernetes large. A blocker target must be met before that tool is released. Generated from `src/verdict-spec.json`.",
  "",
  "| Tool | Peer | Target | Scope | Why |",
  "|---|---|---|---|---|",
  ...verdicts.flatMap((v) => [
    ...v.targets.map((t) => `| ${cell(v.tool)} | ${cell(v.peer)} | ${t.metric} >= ${t.min}x${t.blocker ? ", blocker" : ""} | ${sizes(t.scope)} | ${cell(t.why)} |`),
    ...(v.roadmap ? [`| ${cell(v.tool)} | ${cell(v.peer)} | none for v1 | | ${cell(v.roadmap)} |`] : []),
  ]),
  "",
  "`warm`, `cold` and `rerun` are wall-time ratios of the peer over vxc; `cpu` is the ratio of CPU seconds; `ram` the ratio of peak memory, so `ram >= 1x` means vxc uses no more than the peer.",
  "",
  `Above every target sits the floor: ${spec.floor.why} The section "The 10x floor" of \`docs/benchmarks/results.md\` lists each peer, corpus, scenario and metric below it, and \`mise run bench:verdict\` fails while any is listed. A cached vxc run counts against a peer only under the cache fairness rule: the peer has no equivalent cache, or it runs with the cache its users have. A row turns green only through records: once both sides of a \`scenarios.json\` scenario are recorded with \`mise run bench\`, that pair replaces the session row of the same pair, corpus and mode.`,
  "",
].join("\n");

function section(text, heading, body, before) {
  const start = text.indexOf(`\n${heading}\n`);
  if (start >= 0) {
    const next = text.indexOf("\n## ", start + 1);
    return text.slice(0, start + 1) + body + (next >= 0 ? "\n" + text.slice(next + 1) : "");
  }
  const at = before ? text.indexOf(`\n${before}`) : -1;
  return at >= 0 ? text.slice(0, at + 1) + body + "\n" + text.slice(at + 1) : `${text.trimEnd()}\n\n${body}`;
}

const keys = Object.keys(data);
const own = ["verdicts", "verdictBacklog"];
const tail = keys.slice(keys.length - own.length);
const has = keys.filter((k) => own.includes(k));
if (has.length && tail.join() !== own.join()) throw new Error("data.json: verdicts and verdictBacklog must be its last two keys");
const indent = (v) => JSON.stringify(v, null, 1).replace(/\n/g, "\n ");
const headEnd = has.length ? dataText.lastIndexOf(',\n "verdicts": ') : dataText.lastIndexOf("\n}");
const dataOut = `${dataText.slice(0, headEnd)},\n "verdicts": ${indent(verdicts)},\n "verdictBacklog": ${indent(backlog)}\n}\n`;

const resultsPath = join(bench, "results.md");
const methodPath = join(bench, "methodology.md");
const resultsIn = readFileSync(resultsPath, "utf8");
let resultsOut = section(resultsIn, "## Verdicts", results, "## Go: the same rule");
resultsOut = section(resultsOut, "## The 10x floor", floorSection, "## Measurement backlog");
resultsOut = section(resultsOut, "## Measurement backlog", backlogSection, "## Go: the same rule");
const methodIn = readFileSync(methodPath, "utf8");
const methodOut = section(methodIn, "## Verdict targets", method, "## The machine");

const readmePath = join(root, "README.md");
const readmeIn = readFileSync(readmePath, "utf8");
const marks = ["<!-- generated: verdicts.mjs floor -->\n", "\n<!-- /generated -->"];
const at = readmeIn.indexOf(marks[0]);
const end = readmeIn.indexOf(marks[1], at);
if (at < 0 || end < 0) throw new Error("README.md: no floor line markers");
const readmeOut = readmeIn.slice(0, at + marks[0].length) + floorLine + readmeIn.slice(end);

if (process.argv.includes("--floor")) {
  const report = process.argv.includes("--report");
  if (!report) {
    for (const r of red) console.log(`below ${r.pair} ${r.corpus} ${r.scenario ?? r.mode} ${r.metric}${r.coarse ? " (coarse)" : ""}: ${r.x}x, gap ${r.gap}x`);
    for (const u of unmeasured) console.log(`unmeasured ${u.pair} ${u.corpus ?? "all"} ${u.scenario ?? u.mode ?? "all"} ${u.metric ?? "all"}`);
    for (const u of stale) console.log(`stale ${u.pair} ${u.corpus ?? "all"} ${u.scenario ?? u.mode ?? "all"}: ${u.why}`);
    for (const u of bounded) console.log(`bounded ${u.pair} ${u.corpus} ${u.scenario ?? u.mode}: ${u.why}`);
  }
  console.log(`${FLOOR}x floor: ${met.length} met, ${red.length} below, ${stale.length} stale, ${unmeasured.length} unmeasured, ${bounded.length} bounded, ${info.length} information only`);
  process.exit(report || (!red.length && !unmeasured.length && !stale.length) ? 0 : 1);
}

const currentPath = join(here, "current.json");
const currentIn = existsSync(currentPath) ? readFileSync(currentPath, "utf8") : "";
const currentOut = `${JSON.stringify({ why: spec.current.why, current: history.filter(now).map((r) => r.id) }, null, 1)}\n`;
const outputs = [
  [currentPath, currentIn, currentOut],
  [join(here, "data.json"), dataText, dataOut],
  [resultsPath, resultsIn, resultsOut],
  [methodPath, methodIn, methodOut],
  [readmePath, readmeIn, readmeOut],
];
if (process.argv.includes("--check")) {
  const stale = outputs.filter(([, a, b]) => a !== b).map(([f]) => f);
  if (stale.length) {
    console.error(`stale, run node docs/benchmarks/src/verdicts.mjs: ${stale.join(", ")}`);
    process.exit(1);
  }
} else {
  for (const [f, a, b] of outputs) if (a !== b) writeFileSync(f, b);
}
console.log(`${verdicts.length} verdicts (${verdicts.filter((v) => v.status === "measured").length} measured), ${backlog.length} backlog rows`);
