import { useState } from 'react';
import type { Bench, Case, CaseRow } from '@/lib/bench-model';
import { duration, upTo } from '@/lib/format';
import type { Lang } from '@/lib/i18n';
import { BenchTitle } from './bench-title';
import { CorpusButton, CorpusLink } from './corpus-link';
import { Facts, Fold } from '@/kit';
import { Select } from '@/kit/form';
import { Segmented } from '@/kit/segmented';
import { Bars, type BarRow } from './ranked-chart';

const copy: Record<Lang, { cases: string; caseN: string; scenarioLabel: string; measured: string; none: string; identical: string; differs: string; fromCase: string; scenario: Record<string, string>; corpus: string; all: string; pending: string; faster: string; rules: string; vxlintRules: string; peerRules: string; parity: string; peers: string; ci: string; runs: string; lead: string; findings: string; how: string }> = {
  en: {
    cases: 'Case',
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
    how: 'How this case is run',
  },
  'pt-br': {
    cases: 'Caso',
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
    how: 'Como este caso é rodado',
  },
};

type Measured = CaseRow & { ratio: number; peer_s: number; vxlint_s: number };

const isMeasured = (r: CaseRow): r is Measured => !r.pending && r.ratio != null && r.peer_s != null && r.vxlint_s != null;

/** The topic of a case: its name without the "Case N ·" prefix data.json writes. */
const topic = (c: Case) => c.name.replace(/^[^·]*·\s*/, '');

const ticked = (text: string) => text.split('`').map((part, at) => (at % 2 ? <code key={at}>{part}</code> : part));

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
  const note = (r: CaseRow) => (
    <>
      <CorpusLink refs={bench.refs} id={r.corpus} lang={lang} />
      {r.peerVersion ? ` · ${r.peerVersion}` : ''}
      {origin(r)}
      {r.findings != null ? ` · ${upTo(lang, r.findings, 0)} ${t.findings}` : ''}
    </>
  );
  const bars: BarRow[] = [
    ...measured.map((r) => ({
      key: key(r),
      name: r.peer,
      note: note(r),
      lines: [
        { name: r.peer, value: r.peer_s, text: duration(lang, r.peer_s) },
        { name: 'vxlint', value: r.vxlint_s, text: duration(lang, r.vxlint_s), ours: true },
      ],
      aside: (
        <>
          <strong>{upTo(lang, r.ratio, r.ratio >= 100 ? 0 : 1)}×</strong>
          <span>{t.faster}</span>
          <span>
            {r.ratio_ci95 ? `${t.ci} ${upTo(lang, r.ratio_ci95[0], 1)}–${upTo(lang, r.ratio_ci95[1], 1)}×` : ''}
          </span>
          <span>{r.runs ? `${r.runs} ${t.runs}` : ''}</span>
        </>
      ),
    })),
  ];
  return (
    <section className="cases-view bx k-card bx-box not-prose" aria-label={t.cases}>
      <div className="bx-head">
        <BenchTitle className="case-topic">{topic(current)}</BenchTitle>
        <p className="case-description">{ticked(current.description)}</p>
      </div>
      <div className="bx-controls results-controls">
        <div data-group="case">
          <Select label={t.cases} value={current.id} items={cases.map((c, i) => ({ value: c.id, label: `${t.caseN} ${i + 1}: ${topic(c)}` }))} onChange={setCaseId} />
        </div>
        <div data-group="corpus">
          <Select label={t.corpus} value={shown} items={[{ value: 'all', label: t.all }, ...current.corpora.map((c) => ({ value: c, label: c }))]} onChange={setCorpus} />
        </div>
        {scenarios.length > 1 ? (
          <div data-group="scenario">
            <Segmented label={t.scenarioLabel} value={sc} choices={scenarios.map((x) => ({ value: x, label: t.scenario[x] ?? x }))} onChange={setScenario} />
          </div>
        ) : null}
      </div>
      <p className="bx-muted">
        {t.lead} <span className="case-count">{upTo(lang, measured.length, 0)}/{upTo(lang, rows.length, 0)} {t.measured}.</span>
      </p>
      {measured.length === 0 ? <p data-empty="">{t.none}</p> : null}
      <Bars rows={bars} max={max} className="case-rows" />
      {shown === 'all' ? null : <CorpusButton refs={bench.refs} id={shown} lang={lang} />}
      <div>
        {pending.length ? (
          <Fold title={`${upTo(lang, pending.length, 0)} ${t.pending}`}>
            <ul className="case-pending">
              {pending.map((r) => (
                <li key={key(r)}>
                  {r.peer} · {note(r)}
                </li>
              ))}
            </ul>
          </Fold>
        ) : null}
        <Fold title={t.how}>
          <Facts
            items={[
              [t.vxlintRules, <code>{current.rules.vxlint.join(', ')}</code>],
              [t.peerRules, <code>{current.rules.peer.join(', ')}</code>],
              [t.peers, current.peers.map((p) => `${p.tool} ${p.version} (${p.config})`).join(' · ')],
              [
                t.parity,
                <>
                  {current.parity.note ?? null}
                  {current.parity.rows.length ? (
                    <ul className="case-parity">
                      {current.parity.rows.map((p) => (
                        <li key={`${p.corpus}-${p.peer}`}>
                          <CorpusLink refs={bench.refs} id={p.corpus} lang={lang} /> · {p.peer}: {upTo(lang, p.findings, 0)} {p.identical ? t.identical : t.differs}
                        </li>
                      ))}
                    </ul>
                  ) : null}
                </>,
              ],
            ]}
          />
        </Fold>
      </div>
    </section>
  );
}
