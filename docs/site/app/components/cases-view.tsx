import { useState } from 'react';
import type { Bench, Case, CaseRow } from '@/lib/bench-model';
import type { Lang } from '@/lib/i18n';
import { CorpusButton, CorpusLink } from './corpus-link';
import { Segmented } from './segmented';

const copy: Record<Lang, { cases: string; caseN: string; scenarioLabel: string; measured: string; none: string; identical: string; differs: string; fromCase: string; scenario: Record<string, string>; corpus: string; all: string; pending: string; faster: string; rules: string; vxlintRules: string; peerRules: string; parity: string; peers: string; ci: string; runs: string; lead: string; findings: string }> = {
  en: {
    cases: 'Cases',
    caseN: 'Case',
    scenarioLabel: 'Scenario',
    measured: 'measured',
    none: 'Nothing in this view is measured yet; every row below is pending.',
    identical: 'identical findings',
    differs: 'findings differ',
    fromCase: 'case',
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
    caseN: 'Caso',
    scenarioLabel: 'Cenário',
    measured: 'medidos',
    none: 'Nada nesta visão foi medido ainda; todas as linhas abaixo estão pendentes.',
    identical: 'achados idênticos',
    differs: 'achados diferentes',
    fromCase: 'caso',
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

type Measured = CaseRow & { ratio: number; peer_s: number; vxlint_s: number };

const isMeasured = (r: CaseRow): r is Measured => !r.pending && r.ratio != null && r.peer_s != null && r.vxlint_s != null;

/** The topic of a case: its name without the "Case N ·" prefix data.json writes. */
const topic = (c: Case) => c.name.replace(/^[^·]*·\s*/, '');

/** The same-work cases: Case 1…N in id order, scenario and repository filters, and one bar pair per peer and repository, the biggest gap first, then the rows still pending. */
export function CasesView({ bench, lang }: { bench: Pick<Bench, 'cases' | 'refs'>; lang: Lang }) {
  const t = copy[lang];
  const cases = bench.cases;
  const [caseId, setCaseId] = useState(cases[0]?.id ?? '');
  const [scenario, setScenario] = useState('warm');
  const [corpus, setCorpus] = useState('all');
  const current: Case | undefined = cases.find((c) => c.id === caseId) ?? cases[0];
  if (!current) return null;
  const scenarios = current.scenarios;
  const sc = scenarios.includes(scenario) ? scenario : scenarios[0]!;
  const corpusOrder = (id: string) => current.corpora.indexOf(id);
  const shown = corpus === 'all' || current.corpora.includes(corpus) ? corpus : 'all';
  const rows = current.rows.filter((r) => r.scenario === sc && (shown === 'all' || r.corpus === shown));
  const measured = rows.filter(isMeasured).sort((a, b) => b.ratio - a.ratio);
  const pending = rows.filter((r) => !isMeasured(r)).sort((a, b) => corpusOrder(a.corpus) - corpusOrder(b.corpus) || a.peer.localeCompare(b.peer));
  const max = Math.max(1, ...measured.map((r) => r.peer_s));
  const key = (r: CaseRow) => `${r.source ?? 0}-${r.peer}-${r.corpus}`;
  const origin = (r: CaseRow) => (r.source ? ` · ${t.fromCase} ${r.source}` : '');
  return (
    <section className="cases-view bubble" aria-label={t.cases}>
      <div data-group="case" className="case-pills">
        <Segmented label={t.cases} value={current.id} options={cases.map((c) => c.id)} names={Object.fromEntries(cases.map((c, i) => [c.id, `${t.caseN} ${i + 1}`]))} onChange={setCaseId} tabs />
      </div>
      <div className="case-head">
        <h3 className="case-topic">{topic(current)}</h3>
        <p className="case-description">{current.description}</p>
      </div>
      <div className="results-controls">
        {scenarios.length > 1 ? (
          <div data-group="scenario">
            <Segmented label={t.scenarioLabel} value={sc} options={scenarios} names={{ ...Object.fromEntries(scenarios.map((x) => [x, x])), ...t.scenario }} onChange={setScenario} />
          </div>
        ) : null}
        <div data-group="corpus">
          <Segmented label={t.corpus} value={shown} options={['all', ...current.corpora]} names={{ all: t.all, ...Object.fromEntries(current.corpora.map((c) => [c, c])) }} onChange={setCorpus} mono />
          {shown === 'all' ? null : <CorpusButton refs={bench.refs} id={shown} lang={lang} />}
        </div>
      </div>
      <p className="ranked-note">
        {t.lead} <span className="case-count">{n(measured.length, lang, 0)}/{n(rows.length, lang, 0)} {t.measured}.</span>
      </p>
      <ol className="case-rows">
        {measured.length === 0 ? <li className="bubble" data-empty>{t.none}</li> : null}
        {measured.map((r) => (
          <li key={key(r)} className="bubble">
            <span className="case-label">
              <span className="ranked-name">{r.peer}</span>
              <span className="ranked-setup">
                <CorpusLink refs={bench.refs} id={r.corpus} lang={lang} />
                {r.peerVersion ? ` · ${r.peerVersion}` : ''}
                {origin(r)}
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
          <li key={`${key(r)}-pending`} className="bubble" data-pending>
            <span className="case-label">
              <span className="ranked-name">{r.peer}</span>
              <span className="ranked-setup">
                <CorpusLink refs={bench.refs} id={r.corpus} lang={lang} />
                {r.peerVersion ? ` · ${r.peerVersion}` : ''}
                {origin(r)}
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
          <dd>
            {current.parity.note ?? null}
            {current.parity.rows.length ? (
              <ul className="case-parity">
                {current.parity.rows.map((p) => (
                  <li key={`${p.corpus}-${p.peer}`}>
                    <span className="mono"><CorpusLink refs={bench.refs} id={p.corpus} lang={lang} /></span> · {p.peer}: {n(p.findings, lang, 0)} {p.identical ? t.identical : t.differs}
                  </li>
                ))}
              </ul>
            ) : null}
          </dd>
        </div>
      </dl>
    </section>
  );
}
