import { existsSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const historyPath = process.env.VX_HISTORY ?? new URL("../../docs/benchmarks/history.jsonl", import.meta.url).pathname;
const invalid = new Set(
  readFileSync(historyPath, "utf8").split("\n").filter(Boolean).map((l) => JSON.parse(l))
    .filter((r) => r.source === "correction" && r.invalid && /uc3-full-run/.test(r.note ?? ""))
    .map((r) => `${r.corpus}:${r.mode}`),
);
const out = process.env.VX_USECASES_OUT ?? join(process.env.HOME, ".cache/gvl-bench/usecases/out");
const dataPath = process.argv[2];
const read = (f) => readFileSync(join(out, f), "utf8");
const has = (f) => existsSync(join(out, f));
const r3 = (x) => (x == null ? null : Math.round(x * 1000) / 1000);
const r4 = (x) => (x == null ? null : Math.round(x * 10000) / 10000);
const median = (xs) => {
  const s = [...xs].sort((a, b) => a - b);
  const m = s.length >> 1;
  return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2;
};

function compareText(f) {
  const lines = read(f).split("\n");
  const pick = (name) => {
    const l = lines.find((x) => x.startsWith(name + " "));
    const ci = l.match(/\[([\d.]+), ([\d.]+)\]/);
    const cols = l.replace(/\[.*?\]/, "").trim().split(/\s+/);
    const p = l.trim().endsWith("< 0.001") ? 0.001 : Number(cols.at(-1));
    const v = lines.find((x) => x.startsWith(name + ": "))?.match(/ratio ([\d.]+)x, 95% CI \[([\d.]+), ([\d.]+)\]/);
    const faster = /: B (faster|cheaper|lighter)/.test(lines.find((x) => x.startsWith(name + ": ")) ?? "");
    const ratio = v && faster ? Number(v[1]) : 1 / Number(cols[5]);
    const bounds = v && faster ? [Number(v[2]), Number(v[3])] : [1 / Number(ci[2]), 1 / Number(ci[1])];
    return { aMed: Number(cols[1]), aMin: Number(cols[2]), bMed: Number(cols[3]), bMin: Number(cols[4]), ratio, ci: bounds, p, pBelow: l.includes("< 0.001") };
  };
  const runs = lines.find((l) => l.startsWith("runs:")).match(/A=(\d+) B=(\d+)/);
  return { wall: pick("wall_s"), cpu: pick("cpu_s"), rss: pick("maxrss_kib"), runs: Number(runs[1]) };
}

function pairRow(id, useCase, corpus, scope, mode, c, extra = {}) {
  return {
    id, useCase, corpus, scope, mode, tool: "vxlint", incumbent: "golangci-lint", tier: "equal", status: "measured", runs: c.runs,
    incumbentWallS: r4(c.wall.aMed), incumbentWallMinS: r4(c.wall.aMin), incumbentCpuS: r4(c.cpu.aMed), incumbentRssMB: r3(c.rss.aMed / 1024),
    vxcWallS: r4(c.wall.bMed), vxcWallMinS: r4(c.wall.bMin), vxcCpuS: r4(c.cpu.bMed), vxcRssMB: r3(c.rss.bMed / 1024),
    wallRatio: r3(c.wall.ratio), wallRatioCI95: c.runs >= 5 ? c.wall.ci.map(r3) : null, pValue: c.runs >= 5 ? c.wall.p : null, pBelow: c.runs >= 5 ? c.wall.pBelow : null,
    cpuRatio: r3(c.cpu.ratio), ...extra,
  };
}

function runTsv(f) {
  const by = {};
  for (const l of read(f).trim().split("\n")) {
    const c = l.split("\t");
    if (c.length < 10 || !c[4].startsWith("cold")) continue;
    (by[c[1]] ??= []).push({ wall: Number(c[5]), cpu: Number(c[6]) + Number(c[7]), rss: Number(c[8]) / 1024, exit: Number(c[9]) });
  }
  return by;
}

function seeded(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function bootMedianCI(xs, n = 10000, seed = 1) {
  const rnd = seeded(seed);
  const meds = [];
  for (let i = 0; i < n; i++) meds.push(median(xs.map(() => xs[Math.floor(rnd() * xs.length)])));
  meds.sort((a, b) => a - b);
  return [meds[Math.floor(0.025 * n)], meds[Math.ceil(0.975 * n) - 1]];
}

function signTestP(ratios) {
  const n = ratios.length;
  const k = Math.min(ratios.filter((r) => r > 1).length, ratios.filter((r) => r < 1).length);
  let c = 1, s = 0;
  for (let i = 0; i <= n; i++) {
    if (i <= k) s += c;
    c = (c * (n - i)) / (i + 1);
  }
  return Math.min(1, (2 * s) / 2 ** n);
}

function norm(text, root) {
  return text.split("\n").filter((l) => /^[^ ]+:\d+:\d+: /.test(l)).map((l) => l.replace(root + "/", "").replace(/ \((gochecknoinits|forbidigo|depguard)\)$/, "")).sort();
}

function uc2(corpus, mode) {
  const files = readdirSync(out).filter((f) => f.startsWith(`uc2-${corpus}-`) && f.endsWith(`-${mode}.tsv`)).sort();
  const prs = [];
  for (const f of files) {
    const pr = f.split("-")[2];
    const rows = read(f).trim().split("\n").slice(1).map((l) => l.split("\t"));
    const a = rows.find((r) => r[1] === "A"), b = rows.find((r) => r[1] === "B");
    if (!a || !b) continue;
    const root = join(process.env.HOME, ".cache/gvl-bench/usecases/work", corpus);
    const gl = norm(read(f.replace(".tsv", ".gl.txt")), root), vx = norm(read(f.replace(".tsv", ".vx.txt")), root);
    const same = gl.length === vx.length && gl.every((l, i) => l === vx[i]);
    prs.push({ pr, findings: vx.length, parity: same, glExit: Number(a[7]), incumbentWallS: Number(a[2]), incumbentCpuS: Number(a[5]), incumbentRssMB: r3(Number(a[6]) / 1024), vxcWallS: Number(b[2]), vxcCpuS: Number(b[5]), vxcRssMB: r3(Number(b[6]) / 1024) });
  }
  const ok = prs.filter((p) => p.parity && (p.glExit === 0 || p.glExit === 1));
  if (!ok.length) return null;
  const wr = ok.map((p) => p.incumbentWallS / p.vxcWallS), cr = ok.map((p) => p.incumbentCpuS / p.vxcCpuS);
  return {
    id: `uc2-${corpus}-${mode}`, useCase: "pr-ci", corpus, scope: "whole module, one run per tool per merged PR", mode, tool: "vxlint", incumbent: "golangci-lint", tier: "equal", status: "measured",
    runs: ok.length, dropped: prs.length - ok.length,
    incumbentWallS: r4(median(ok.map((p) => p.incumbentWallS))), incumbentCpuS: r4(median(ok.map((p) => p.incumbentCpuS))), incumbentRssMB: r3(median(ok.map((p) => p.incumbentRssMB))),
    vxcWallS: r4(median(ok.map((p) => p.vxcWallS))), vxcCpuS: r4(median(ok.map((p) => p.vxcCpuS))), vxcRssMB: r3(median(ok.map((p) => p.vxcRssMB))),
    wallRatio: r3(median(wr)), wallRatioCI95: ok.length >= 3 ? bootMedianCI(wr).map(r3) : null, pValue: r4(signTestP(wr)), pBelow: false, cpuRatio: r3(median(cr)),
    prs: prs.map((p) => ({ ...p, incumbentWallS: r3(p.incumbentWallS), incumbentCpuS: r3(p.incumbentCpuS), vxcWallS: r4(p.vxcWallS), vxcCpuS: r4(p.vxcCpuS) })),
  };
}

const rows = [];
for (const n of [1, 10]) {
  const label = `uc1-kubernetes-${n}-file`;
  if (!has(`${label}.txt`)) continue;
  const parity = read(`${label}.parity`).match(/findings (\d+), differences (\d+)/);
  rows.push(pairRow(`${label}-lint`, "inner-loop", "kubernetes", `${n}-file edit`, "warm", compareText(`${label}.txt`), { findings: Number(parity[1]), parityDifferences: Number(parity[2]) }));
  if (has(`${label}-incumbent.tsv`)) {
    const by = runTsv(`${label}-incumbent.tsv`);
    for (const [name, tool, product] of [["gofmt-l", "gofmt -l", "vxfmt"], ["goimports-l", "goimports -l", "vxfmt"], ["go-test", "go test", "vxtest"]]) {
      const s = by[name];
      rows.push({
        id: `${label}-${name}`, useCase: "inner-loop", corpus: "kubernetes", scope: `${n}-file edit`, mode: "warm", tool: product, incumbent: tool, tier: "tool", status: "not shipped",
        runs: s?.length ?? 0, incumbentWallS: s ? r4(median(s.map((x) => x.wall))) : null, incumbentCpuS: s ? r4(median(s.map((x) => x.cpu))) : null, incumbentRssMB: s ? r3(median(s.map((x) => x.rss))) : null,
        vxcWallS: null, vxcCpuS: null, wallRatio: null,
      });
    }
  }
}
for (const c of ["prometheus", "kubernetes"]) for (const m of ["cold", "restored"]) { const r = uc2(c, m); if (r) rows.push(r); }
for (const m of ["warm", "cold"]) {
  if (!has(`uc3-kubernetes-${m}.txt`) || invalid.has(`kubernetes:${m}`)) continue;
  const parity = read("uc3-kubernetes.parity").match(/findings (\d+), differences (\d+)/);
  rows.push(pairRow(`uc3-kubernetes-${m}`, "full-run", "kubernetes", "whole module", m, compareText(`uc3-kubernetes-${m}.txt`), { findings: Number(parity[1]), parityDifferences: Number(parity[2]) }));
}

const prices = {
  githubLinux4Core: { usdPerMinute: 0.012, sku: "linux_4_core", what: "GitHub-hosted larger runner, Linux 4-core x64, per minute; each job rounds up to the whole minute", url: "https://docs.github.com/en/billing/reference/actions-runner-pricing", accessed: "2026-11-22" },
  githubLinux2Core: { usdPerMinute: 0.006, sku: "actions_linux", what: "GitHub-hosted standard runner, Linux 2-core x64, per minute", url: "https://docs.github.com/en/billing/reference/actions-runner-pricing", accessed: "2026-11-22" },
  azureD4sV5: { usdPerHour: 0.192, vcpus: 4, sku: "Standard_D4s_v5, Linux, East US, pay-as-you-go", url: "https://prices.azure.com/api/retail/prices?$filter=serviceName eq 'Virtual Machines' and armRegionName eq 'eastus' and armSkuName eq 'Standard_D4s_v5' and priceType eq 'Consumption'", accessed: "2026-11-22" },
  energy: { wattsPerBusyVcpu: 3.76, what: "Cloud Carbon Footprint coefficient: Azure average max watts per vCPU (no PUE applied)", url: "https://www.cloudcarbonfootprint.org/docs/methodology", accessed: "2026-11-22" },
};
const vcpuSecondUsd = prices.azureD4sV5.usdPerHour / prices.azureD4sV5.vcpus / 3600;
const assumptions = {
  prsPerMonth: 1000,
  lintRunsPerPr: 1,
  engineers: 100,
  prsPerEngineerPerMonth: 10,
  lintedEditsPerEngineerPerDay: 20,
  workdaysPerMonth: 21,
  coresPerMeasuredCore: 1,
};

function project(row, label) {
  if (!row) return null;
  const n = assumptions.prsPerMonth * assumptions.lintRunsPerPr;
  const minutes = (s) => (s * n) / 60;
  const ghStep = (s) => minutes(s) * prices.githubLinux4Core.usdPerMinute;
  const ghRounded = (s) => n * Math.ceil(s / 60) * prices.githubLinux4Core.usdPerMinute;
  const cloud = (cpu) => cpu * n * vcpuSecondUsd;
  const kwh = (cpu) => (cpu * n * prices.energy.wattsPerBusyVcpu) / 3600 / 1000;
  return {
    id: `per-1000-prs-${row.id}`, basis: row.id, label, kind: "projection",
    runnerMinutes: { incumbent: r3(minutes(row.incumbentWallS)), vxc: r3(minutes(row.vxcWallS)) },
    githubUsdStepMinutes: { incumbent: r3(ghStep(row.incumbentWallS)), vxc: r3(ghStep(row.vxcWallS)), saved: r3(ghStep(row.incumbentWallS) - ghStep(row.vxcWallS)) },
    githubUsdOwnJobRounded: { incumbent: r3(ghRounded(row.incumbentWallS)), vxc: r3(ghRounded(row.vxcWallS)), saved: r3(ghRounded(row.incumbentWallS) - ghRounded(row.vxcWallS)) },
    cloudUsdCpu: { incumbent: r3(cloud(row.incumbentCpuS)), vxc: r4(cloud(row.vxcCpuS)), saved: r3(cloud(row.incumbentCpuS) - cloud(row.vxcCpuS)) },
    energyKWh: { incumbent: r3(kwh(row.incumbentCpuS)), vxc: r4(kwh(row.vxcCpuS)), saved: r3(kwh(row.incumbentCpuS) - kwh(row.vxcCpuS)) },
    prsPerRunnerHour: { incumbent: r3(3600 / row.incumbentWallS), vxc: Math.round(3600 / row.vxcWallS) },
  };
}

const byId = Object.fromEntries(rows.map((r) => [r.id, r]));
const projections = [
  project(byId["uc2-kubernetes-restored"], "Kubernetes-size module, CI runner with the build and lint caches restored from main"),
  project(byId["uc2-kubernetes-cold"], "Kubernetes-size module, fresh CI runner with no cache"),
  project(byId["uc2-prometheus-restored"], "Prometheus-size module, CI runner with the caches restored from main"),
  project(byId["uc2-prometheus-cold"], "Prometheus-size module, fresh CI runner with no cache"),
].filter(Boolean);

const nightly = ["uc3-kubernetes-cold", "uc3-kubernetes-warm"].map((id) => byId[id]).filter(Boolean).map((r) => ({
  id: `nightly-${r.id}`, basis: r.id, kind: "derived", useCase: "nightly",
  incumbentCpuS: r.incumbentCpuS, vxcCpuS: r.vxcCpuS,
  usdPerRunCloud: { incumbent: r4(r.incumbentCpuS * vcpuSecondUsd), vxc: r.vxcCpuS * vcpuSecondUsd },
  usdPerRunGithub4Core: { incumbent: r4(Math.ceil(r.incumbentWallS / 60) * prices.githubLinux4Core.usdPerMinute), vxc: r4(Math.ceil(r.vxcWallS / 60) * prices.githubLinux4Core.usdPerMinute) },
  usdPerYearNightlyCloud: { incumbent: r3(365 * r.incumbentCpuS * vcpuSecondUsd), vxc: r4(365 * r.vxcCpuS * vcpuSecondUsd) },
}));

const queue = ["uc2-kubernetes-restored", "uc2-kubernetes-cold", "uc2-prometheus-restored", "uc2-prometheus-cold"].map((id) => byId[id]).filter(Boolean).map((r) => ({
  id: `queue-${r.id}`, basis: r.id, kind: "derived", useCase: "merge-queue",
  prsPerHour: { incumbent: r3(3600 / r.incumbentWallS), vxc: Math.round(3600 / r.vxcWallS) },
}));

const team = (() => {
  const inner = byId["uc1-kubernetes-1-file-lint"];
  const pr = byId["uc2-kubernetes-restored"] ?? byId["uc2-prometheus-restored"];
  if (!inner || !pr) return null;
  const a = assumptions;
  const edits = a.engineers * a.lintedEditsPerEngineerPerDay * a.workdaysPerMonth;
  const prs = a.engineers * a.prsPerEngineerPerMonth;
  const waitH = (s) => (edits * s) / 3600;
  return {
    id: "per-100-engineers", kind: "projection", basis: [inner.id, pr.id],
    lintedEditsPerMonth: edits, prsPerMonth: prs,
    developerWaitHoursPerMonth: { incumbent: r3(waitH(inner.incumbentWallS)), vxc: r3(waitH(inner.vxcWallS)), saved: r3(waitH(inner.incumbentWallS) - waitH(inner.vxcWallS)) },
    ciRunnerMinutesPerMonth: { incumbent: r3((prs * pr.incumbentWallS) / 60), vxc: r3((prs * pr.vxcWallS) / 60) },
    ciUsdPerMonthGithubStep: { incumbent: r3(((prs * pr.incumbentWallS) / 60) * prices.githubLinux4Core.usdPerMinute), vxc: r4(((prs * pr.vxcWallS) / 60) * prices.githubLinux4Core.usdPerMinute) },
    ciUsdPerMonthCloudCpu: { incumbent: r3(prs * pr.incumbentCpuS * vcpuSecondUsd), vxc: r4(prs * pr.vxcCpuS * vcpuSecondUsd) },
  };
})();

const usecases = {
  session: rows.length ? "usecases-2026-11-22" : null,
  scope: "Lint stage only, equal work: vxlint no-init, forbid-call and deny-import against golangci-lint with only gochecknoinits, forbidigo and depguard, the same findings checked before every ratio. Checkout, module download, build and tests are outside every number.",
  rows,
  pending: [
    { tool: "vxfmt", useCases: ["inner-loop", "pr-ci", "full-run", "nightly", "merge-queue"], status: "not shipped", incumbent: "gofmt, goimports" },
    { tool: "vxtest", useCases: ["inner-loop", "pr-ci", "full-run", "nightly", "merge-queue"], status: "not shipped", incumbent: "go test" },
    { tool: "parser", useCases: ["full-run"], status: "inside vxlint", incumbent: "go/parser" },
  ],
  prices,
  vcpuSecondUsd,
  assumptions,
  formulas: {
    runnerMinutes: "PRs x lint runs per PR x median wall seconds / 60",
    githubUsdStepMinutes: "runner minutes x USD per minute of the linux_4_core runner; the lint step runs inside a job that exists anyway, so no rounding is charged to it",
    githubUsdOwnJobRounded: "PRs x ceil(median wall seconds / 60) x USD per minute; the lint step as its own job, which GitHub rounds up to the whole minute",
    cloudUsdCpu: "PRs x median CPU seconds x (USD per hour of Standard_D4s_v5 / 4 vCPU / 3600); one measured core counted as one vCPU",
    energyKWh: "PRs x median CPU seconds x 3.76 W / 3600 / 1000",
    prsPerRunnerHour: "3600 / median wall seconds of the lint stage, one PR at a time on one runner",
    developerWait: "engineers x linted edits per engineer per day x workdays x median wall seconds of the inner-loop lint / 3600",
  },
  projections,
  nightly,
  queue,
  team,
};

if (dataPath) {
  const text = readFileSync(dataPath, "utf8");
  const block = ` "usecases": ${JSON.stringify(usecases, null, 1).replace(/\n/g, "\n ")}`;
  const start = text.search(/^ "usecases": /m);
  let next;
  if (start >= 0) {
    const rest = text.slice(start + 1).search(/^ "[A-Za-z]+": /m);
    next = rest >= 0 ? start + 1 + rest : text.lastIndexOf("\n}");
  }
  const updated = start < 0
    ? text.replace(/\n}\s*$/, `,\n${block}\n}\n`)
    : text.slice(0, start) + block + (text.slice(next).startsWith("\n}") ? "" : ",\n") + text.slice(next);
  JSON.parse(updated);
  writeFileSync(dataPath, updated);
}
process.stdout.write(JSON.stringify(usecases, null, 2) + "\n");
