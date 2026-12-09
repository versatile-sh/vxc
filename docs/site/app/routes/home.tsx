import { Fragment } from 'react';
import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { Link } from 'react-router';
import type { Route } from './+types/home';
import { baseOptions } from '@/lib/layout.shared';
import { SiteHeader } from '@/components/site-header';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { seo, softwareApplication } from '@/lib/seo';
import { installCommand, org, repoUrl, withGo } from '@/lib/shared';
import { ui } from '@/lib/ui';
import { ExternalLink } from 'lucide-react';
import { buildBench } from '@/lib/bench';
import { buildRace, buildSavings } from '@/lib/race';
import { SavingsCalculator } from '@/components/savings';
import { HeroRace } from '@/components/hero-race';
import { ToolTiles } from '@/components/tool-tiles';
import { ParityTable } from '@/components/parity-table';
import { CopyCommand } from '@/components/copy';
import { corpusTitle, corpusUrl, opensInNewTab } from '@/lib/corpora';
import { BenchViews } from '@/components/bench-views';
import { viewsCopy } from '@/lib/bench-copy';
import { CorpusText } from '@/components/corpus-link';
import { SectionBoundary } from '@/components/boundary';
import { InstallTabs } from '@/components/install-tabs';
import { DiscordMark, GitHubMark } from '@/components/logo';
import { DrawnLine } from '@/components/drawn-line';
import { FooterWordmark } from '@/components/footer-wordmark';
import { noOrphan } from '@/lib/headline';
import { HEADLINE_FIT } from '@/lib/headline-fit';
import { readAcceptance } from '@/lib/acceptance';
import { fill, provenAhead, runTokens } from '@/lib/acceptance-model';
import { AcceptanceBoard, AcceptanceParity } from '@/components/acceptance-board';
import { ToolSpotlight } from '@/components/tool-spotlight';
import { isToolShown } from '../../src/visibility';

export function loader({ params }: Route.LoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  const lang = langOf(params.lang);
  return { lang, bench: buildBench(undefined, lang), race: buildRace(undefined, lang), savings: buildSavings(undefined, lang), acceptance: readAcceptance() };
}

export async function clientLoader({ params, serverLoader }: Route.ClientLoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  return serverLoader();
}

export function meta({ loaderData: data }: Route.MetaArgs) {
  const lang: Lang = data?.lang ?? 'en';
  const t = ui[lang];
  return seo({
    lang,
    path: '',
    title: t.meta.title,
    description: t.meta.description,
    extra: [
      softwareApplication(lang),
      {
        '@type': 'FAQPage',
        mainEntity: t.faq.items.map((item) => ({ '@type': 'Question', name: item.q, acceptedAnswer: { '@type': 'Answer', text: withGo(item.a) } })),
      },
    ],
  });
}

function Mascot({ stage, eager = false }: { stage: number; eager?: boolean }) {
  return (
    <img
      className="mascot"
      src={`/mascot/hat-0${stage}.png`}
      alt=""
      width={512}
      height={441}
      loading={eager ? 'eager' : 'lazy'}
      decoding="async"
    />
  );
}

function Headline({ lines }: { lines: [string, string] }) {
  return (
    <h2 className="headline">
      <span className="roman">{noOrphan(lines[0])}</span>
      <span className="answer">{noOrphan(lines[1])}</span>
    </h2>
  );
}

function ToolText({ text, tools, p }: { text: string; tools: { id: string; name: string; href: string }[]; p: string }) {
  return text.split(/\{(\w+)\}/).map((part, i) => {
    const tool = i % 2 === 1 ? tools.find((x) => x.id === part) : undefined;
    return tool ? (
      <Link key={i} className="lead-link" to={`${p}${tool.href}`}>
        {tool.name}
      </Link>
    ) : (
      part
    );
  });
}

const WRITE_SECONDS = 0.9;

function HeroTitle({ lang }: { lang: Lang }) {
  const { lines, wide, narrow, answer } = HEADLINE_FIT[lang];
  const letters = answer.reduce((sum, outline) => sum + outline.letters.length, 0);
  const starts = answer.map((_, index) => answer.slice(0, index).reduce((sum, outline) => sum + outline.letters.length, 0));
  const step = `${Math.min(0.09, WRITE_SECONDS / Math.max(1, letters - 1))}s`;
  return (
    <h1 className="display" style={{ '--fit-wide': wide, '--fit-narrow': narrow, '--step': step } as React.CSSProperties}>
      <span className="roman">{noOrphan(lines[0])}</span>
      <span className="answer">
        {answer.map((outline, index) => (
          <Fragment key={outline.text}>
            {index > 0 ? ' ' : null}
            <span className="sentence">
              <DrawnLine outline={outline} start={starts[index]} cursor={index === answer.length - 1} />
            </span>
          </Fragment>
        ))}
      </span>
    </h1>
  );
}

export default function Home({ loaderData }: Route.ComponentProps) {
  const { lang, bench, race, savings, acceptance } = loaderData;
  const t = ui[lang];
  const p = prefix(lang);
  const tools = t.tools.filter((tool) => isToolShown(tool.id));
  const fmt = t.tools.find((tool) => tool.id === 'vxfmt');
  const fmtTab = race.find((r) => r.id === 'fmt' && r.pairs.some((pair) => pair.measured));
  const ahead = provenAhead(acceptance);
  const measuredViews = bench.verdicts.some((v) => v.status === 'measured');
  const savingSteps = savings.steps.some((s) => s.options.length);
  const tokens = runTokens(acceptance);
  const accLines = (ahead ? t.acceptance.lines : t.acceptance.fallback).map((line) => fill(line, tokens)) as [string, string];

  return (
    <HomeLayout {...baseOptions(lang)} slots={{ header: SiteHeader }} className="landing">
      <main>
        <section className="hero band">
          <div className="hero-copy lit-by">
            <a className="by" href={org.url}>
              {t.hero.by}
            </a>
            <HeroTitle lang={lang} />
            <p className="lead">
              <ToolText text={t.hero.lead} tools={tools} p={p} />
            </p>
            <InstallTabs label={t.hero.install} tabs={t.hero.tabs} coming={t.hero.coming} copy={t.hero.copy} copied={t.hero.copied} />
            <div className="actions hero-actions">
              <Link className="button primary" to={`${p}/docs/guide/getting-started`}>
                {t.hero.start}
              </Link>
              <Link className="button secondary" to={`${p}/docs/guide/benchmarks`}>
                {t.hero.numbers}
              </Link>
              <a className="button quiet-button" href={repoUrl}>
                <GitHubMark />
                {t.hero.github}
              </a>
            </div>
            <p className="note">{withGo(t.hero.note)}</p>
          </div>
          <div className="hero-seat">
            <Mascot stage={1} eager />
            <HeroRace tabs={race} refs={bench.refs} lang={lang} method={`${p}/docs/guide/benchmarks`} grid={`${p}/docs/guide/benchmark-grid`} />
          </div>
          <a className="scroll-cue" href="#repositories" aria-label={t.hero.scroll}>
            <svg viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
              <path d="M3.5 6l4.5 4.5L12.5 6" />
            </svg>
          </a>
        </section>

        <section className="band" id="repositories" aria-labelledby="repositories-title">
          <div className="band-head suite-head">
            <div id="repositories-title">
              <Headline lines={accLines} />
            </div>
            <p className="lead">{fill(ahead ? t.acceptance.lead : t.acceptance.leadFallback, tokens)}</p>
          </div>
          <SectionBoundary lang={lang}>
            <AcceptanceBoard data={acceptance} lang={lang} method={`${p}/docs/learn/benchmark-methodology#the-100-repository-run-what-it-covers`} />
          </SectionBoundary>
        </section>

        {savingSteps ? (
          <section className="band" id="savings" aria-labelledby="savings-title">
            <div className="band-head suite-head">
              <div id="savings-title">
                <Headline lines={t.savings.lines} />
              </div>
              <p className="lead">{t.savings.lead}</p>
            </div>
            <SavingsCalculator data={savings} lang={lang} />
          </section>
        ) : null}

        <section className="band" id="tools" aria-labelledby="tools-title">
          <div className="band-head suite-head">
            <div id="tools-title">
              <Headline lines={t.suite.lines} />
            </div>
            <p className="lead">{t.suite.lead}</p>
          </div>
          <ToolTiles tools={tools} race={race} verdicts={bench.verdicts} lang={lang} p={p} t={t.suite} />
        </section>

        {fmt ? (
          <section className="band" id="vxfmt" aria-labelledby="vxfmt-title">
            <div className="band-head suite-head">
              <div id="vxfmt-title">
                <Headline lines={t.spotlight.fmt.lines} />
              </div>
              <p className="lead">{t.spotlight.fmt.lead}</p>
            </div>
            <ToolSpotlight
              id="vxfmt"
              name={fmt.name}
              what={fmt.what}
              points={t.spotlight.fmt.points}
              commands={t.spotlight.fmt.commands}
              guide={{ label: t.spotlight.guide, to: `${p}${fmt.href}` }}
              bench={{ label: t.spotlight.bench, to: `${p}/docs/guide/benchmarks` }}
              chart={fmtTab ? { tab: fmtTab, title: t.suite.cpu, unit: t.suite.cpuUnit, lang } : undefined}
            />
          </section>
        ) : null}

        <section className="band split reverse" aria-labelledby="how-title">
          <div className="band-head">
            <div id="how-title">
              <Headline lines={t.how.lines} />
            </div>
            <ol className="steps">
              {t.how.steps.map((step) => (
                <li key={step.title}>
                  <strong>{step.title}</strong>
                  <span>{step.text}</span>
                </li>
              ))}
            </ol>
            <Mascot stage={4} />
          </div>
          <div className="terminal" role="figure" aria-label={t.how.output}>
            <p>
              <CorpusText refs={bench.refs} lang={lang} text={t.how.output} />
            </p>
            <pre>
              <code>
                <span className="prompt">$ </span>
                {'vxlint\n'}
                {'args.go:22:6: exported PositionalArgs has no doc comment\n'}
                {'…\n'}
                <span className="stderr">files=36 excluded=1 bytes=511547 findings=576 errors=0 warnings=0</span>
              </code>
            </pre>
          </div>
        </section>

        <section className="band" id="parity" aria-labelledby="parity-title">
          <div className="band-head suite-head">
            <div id="parity-title">
              <Headline lines={t.parity.lines} />
            </div>
            <p className="lead">{t.parity.lead}</p>
          </div>
          <ParityTable verdicts={bench.verdicts} refs={bench.refs} lang={lang} t={t.parity} />
          <SectionBoundary lang={lang}>
            <AcceptanceParity data={acceptance} lang={lang} />
          </SectionBoundary>
        </section>

        {measuredViews ? (
          <section className="band" id="numbers" aria-labelledby="numbers-title">
            <div className="band-head bench-head">
              <div>
                <div id="numbers-title">
                  <Headline lines={t.race.lines} />
                </div>
                <p className="lead">{t.race.lead}</p>
              </div>
              <Mascot stage={6} />
            </div>
            <SectionBoundary lang={lang}>
              <BenchViews bench={bench} lang={lang} t={viewsCopy[lang]} />
            </SectionBoundary>
            <ul className="corpora" aria-label={viewsCopy[lang].corpus}>
              {bench.corpora.map((c) => (
                <li key={c.id}>
                  <a href={corpusUrl(bench.refs[c.id]!)} title={corpusTitle(bench.refs[c.id]!, lang)} target="_blank" rel="noopener noreferrer">
                    <span className="corpus-name">
                      {c.name}
                      <ExternalLink className="corpus-link-icon" aria-hidden="true" />
                      <span className="sr-only"> ({opensInNewTab[lang]})</span>
                    </span>
                    <span className="corpus-what">{viewsCopy[lang].corpora[c.id]}</span>
                    <span className="corpus-facts">
                      {[c.size, c.files ? `${new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR').format(c.files)} ${viewsCopy[lang].goFiles}` : null, c.pin ? `${viewsCopy[lang].commit} ${c.pin}` : null].filter(Boolean).join(' · ')}
                    </span>
                  </a>
                </li>
              ))}
            </ul>
            <div className="actions">
              <Link className="button secondary" to={`${p}/docs/guide/linter/benchmarks`}>
                {t.race.report}
              </Link>
              <Link className="quiet" to={`${p}/docs/guide/benchmark-grid`}>
                {t.race.gridLink}
              </Link>
              <Link className="quiet" to={`${p}/docs/guide/benchmarks`}>
                {t.race.method}
              </Link>
            </div>
          </section>
        ) : null}

        <section className="band faq" aria-labelledby="faq-title">
          <div id="faq-title">
            <Headline lines={t.faq.lines} />
          </div>
          <div className="faq-list">
            {t.faq.items.map((item) => (
              <details key={item.q}>
                <summary>{item.q}</summary>
                <p>
                  <CorpusText refs={bench.refs} lang={lang} text={withGo(item.a)} />
                </p>
              </details>
            ))}
          </div>
        </section>

        <section className="band" id="family" aria-labelledby="family-title">
          <div className="band-head suite-head">
            <div id="family-title">
              <Headline lines={t.family.lines} />
            </div>
            <p className="lead">{t.family.lead}</p>
          </div>
          <ul className="family-list">
            {t.family.items.map((item) => {
              const internal = item.href.startsWith('/');
              const inner = (
                <>
                  <strong>
                    {item.name}
                    {item.preview ? <span className="spotlight-badge">{t.status.preview}</span> : null}
                  </strong>
                  <span>{item.what}</span>
                  {internal ? null : <ExternalLink className="corpus-link-icon" aria-hidden="true" />}
                </>
              );
              return (
                <li key={item.id}>
                  {internal ? (
                    <Link to={`${p}${item.href}`}>{inner}</Link>
                  ) : (
                    <a href={item.href} target="_blank" rel="noopener noreferrer">
                      {inner}
                      <span className="sr-only"> ({opensInNewTab[lang]})</span>
                    </a>
                  )}
                </li>
              );
            })}
          </ul>
        </section>

        <section className="band closing">
          <div className="light-beam" aria-hidden="true" />
          <div className="closing-copy lit-by">
            <Mascot stage={9} />
            <Headline lines={t.close.lines} />
            <p className="lead">{t.close.lead}</p>
            <CopyCommand command={installCommand} label={t.hero.copy} done={t.hero.copied} />
            <div className="actions">
              <Link className="button primary" to={`${p}/docs/guide/linter/quickstart`}>
                {t.close.start}
              </Link>
              <a className="button secondary" href={org.discord}>
                <DiscordMark />
                {t.close.discord}
              </a>
            </div>
          </div>
        </section>
      </main>

      <footer className="site-footer">
        <div className="footer-grid">
          <div>
            <p className="footer-by">
              {t.footer.by}{' '}
              <a href={org.url}>versatile.sh</a>
            </p>
            <div className="socials">
              <a href={org.github} aria-label="GitHub" title="GitHub">
                <GitHubMark />
              </a>
              <a href={org.discord} aria-label="Discord" title="Discord">
                <DiscordMark />
              </a>
            </div>
          </div>
          <nav aria-label={t.footer.docs}>
            <p>{t.footer.docs}</p>
            <Link to={`${p}/docs/guide`}>{t.nav.guide}</Link>
            <Link to={`${p}/docs/learn`}>{t.nav.learn}</Link>
            <Link to={`${p}/docs/contribute`}>{t.nav.contribute}</Link>
            <Link to={`${p}/docs/guide/benchmarks`}>{t.nav.benchmarks}</Link>
          </nav>
          <nav aria-label={t.footer.tools}>
            <p>{t.footer.tools}</p>
            {tools.map((tool) => (
              <Link key={tool.id} to={`${p}${tool.href}`}>
                {tool.name}
              </Link>
            ))}
          </nav>
          <nav aria-label={t.footer.project}>
            <p>{t.footer.project}</p>
            <a href={repoUrl}>GitHub</a>
            <Link to={`${p}/docs/guide/releases`}>{t.footer.changelog}</Link>
            <Link to={`${p}/docs/contribute/security`}>{t.footer.security}</Link>
            <a href={`${repoUrl}/blob/main/LICENSE`}>{t.footer.license}</a>
          </nav>
        </div>
        <FooterWordmark />
      </footer>
    </HomeLayout>
  );
}
