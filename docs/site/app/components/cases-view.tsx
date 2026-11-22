import { useState } from 'react';
import type { Bench, Case, CaseRow } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { PillTabs } from './pill-tabs';

const copy: Record<Lang, { cases: string; scenario: Record<string, string>; corpus: string; all: string; pending: string; faster: string; rules: string; vxlintRules: string; peerRules: string; parity: string; peers: string; ci: string; runs: string; lead: string; findings: string }> = {
  en: {
    cases: 'Cases',
    scenario: { warm: 'Warm', 'cold-ci': 'Cold CI' },
    corpus: 'Repository',
    all: 'All',
    pending: 'pending measurement',
    faster: 'faster',
    rules: 'Rule set',
    vxlintRules: 'vxlint runs',
    peerRules: 'The peers run',
    parity: 'Parity',
    peers: 'Peers',
    ci: '95% CI',
    runs: 'runs',
    lead: 'Each case is one piece of work done by vxlint and by its peers, with the same findings checked before any timing. The biggest gaps come first.',
    findings: 'findings in both',
  },
  'pt-br': {
    cases: 'Casos',
    scenario: { warm: 'Quente', 'cold-ci': 'CI frio' },
    corpus: 'Repositório',
    all: 'Todos',
    pending: 'medição pendente',
    faster: 'mais rápido',
    rules: 'Conjunto de regras',
    vxlintRules: 'O vxlint roda',
    peerRules: 'Os pares rodam',
    parity: 'Paridade',
    peers: 'Pares',
    ci: 'IC 95%',
    runs: 'execuções',
    lead: 'Cada caso é um mesmo trabalho feito pelo vxlint e pelos pares, com os mesmos achados conferidos antes de qualquer medição. As maiores diferenças vêm primeiro.',
    findings: 'achados nos dois',
  },
};

function n(v: number, lang: Lang, d = 1) {
  return new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: d, minimumFractionDigits: 0 }).format(v);
}

function seconds(s: number, lang: Lang) {
  return s < 1 ? `${n(s * 1000, lang, 0)} ms` : `${n(s, lang, s < 10 ? 2 : 1)} s`;
}

/** The same-work cases: a case selector, scenario and repository filters, and one chart of every peer of the case, the biggest gap first. */
export function CasesView({ bench, lang }: { bench: Bench; lang: Lang }) {
  const t = copy[lang];
  const cases = bench.cases;
  const [caseId, setCaseId] = useState(cases[0]?.id ?? '');
  const current: Case | undefined = cases.find((c) => c.id === caseId) ?? cases[0];
  const [scenario, setScenario] = useState(current?.scenarios[0] ?? 'warm');
  const [corpus, setCorpus] = useState('all');
  if (!current) return null;
  const scenarios = current.scenarios;
  const sc = scenarios.includes(scenario) ? scenario : scenarios[0]!;
  const rows = current.rows.filter((r) => r.scenario === sc && (corpus === 'all' || r.corpus === corpus));
  const measured = rows.filter((r): r is CaseRow & { ratio: number; peer_s: number; vxlint_s: number } => !r.pending && r.ratio != null && r.peer_s != null && r.vxlint_s != null).sort((a, b) => b.ratio - a.ratio);
  const pending = rows.filter((r) => r.pending || r.ratio == null);
  const max = Math.max(1, ...measured.map((r) => r.peer_s));
  return (
    <section className="cases-view" aria-label={t.cases}>
      <PillTabs label={t.cases} value={current.id} options={cases.map((c) => c.id)} names={Object.fromEntries(cases.map((c) => [c.id, c.name]))} onChange={(v) => setCaseId(v)} tabs />
      <p className="ranked-note">{t.lead}</p>
      <div className="results-controls">
        {scenarios.length > 1 ? <PillTabs label={t.scenario.warm} value={sc} options={scenarios} names={t.scenario} onChange={setScenario} /> : <span />}
        <PillTabs label={t.corpus} value={corpus} options={['all', ...current.corpora]} names={{ all: t.all, ...Object.fromEntries(current.corpora.map((c) => [c, c])) }} onChange={setCorpus} mono />
      </div>
      <p className="case-description">{current.description}</p>
      <ol className="case-rows">
        {measured.map((r) => (
          <li key={`${r.peer}-${r.corpus}`}>
            <span className="case-label">
              <span className="ranked-name">{r.peer}</span>
              <span className="ranked-setup">
                {r.corpus}
                {r.peerVersion ? ` · ${r.peerVersion}` : ''}
                {r.findings != null ? ` · ${n(r.findings, lang, 0)} ${t.findings}` : ''}
              </span>
            </span>
            <span className="case-bars">
              <span className="case-bar-line">
                <span className="lin-bar" style={{ ['--w' as string]: `${(r.peer_s / max) * 100}%` }} />
                <span className="ranked-time">{seconds(r.peer_s, lang)}</span>
              </span>
              <span className="case-bar-line" data-ours>
                <span className="lin-bar" style={{ ['--w' as string]: `max(4px, ${(r.vxlint_s / max) * 100}%)` }} />
                <span className="ranked-time">vxlint {seconds(r.vxlint_s, lang)}</span>
              </span>
            </span>
            <span className="case-ratio">
              <strong>
                {n(r.ratio, lang, r.ratio >= 100 ? 0 : 1)}× {t.faster}
              </strong>
              <span className="ranked-setup">
                {r.ratio_ci95 ? `${t.ci} ${n(r.ratio_ci95[0], lang)}–${n(r.ratio_ci95[1], lang)}× · ` : ''}
                {r.runs ? `${r.runs} ${t.runs}` : ''}
              </span>
            </span>
          </li>
        ))}
        {pending.map((r) => (
          <li key={`${r.peer}-${r.corpus}-pending`} data-pending>
            <span className="case-label">
              <span className="ranked-name">{r.peer}</span>
              <span className="ranked-setup">
                {r.corpus}
                {r.peerVersion ? ` · ${r.peerVersion}` : ''}
              </span>
            </span>
            <span className="missing">{t.pending}</span>
            <span />
          </li>
        ))}
      </ol>
      <dl className="case-facts">
        <div>
          <dt>{t.vxlintRules}</dt>
          <dd className="mono">{current.rules.vxlint.join(', ')}</dd>
        </div>
        <div>
          <dt>{t.peerRules}</dt>
          <dd className="mono">{current.rules.peer.join(', ')}</dd>
        </div>
        <div>
          <dt>{t.peers}</dt>
          <dd>{current.peers.map((p) => `${p.tool} ${p.version} (${p.config})`).join(' · ')}</dd>
        </div>
        <div>
          <dt>{t.parity}</dt>
          <dd>{current.parity}</dd>
        </div>
      </dl>
    </section>
  );
}
