import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { Link } from 'react-router';
import type { Route } from './+types/home';
import { baseOptions } from '@/lib/layout.shared';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { seo, softwareApplication } from '@/lib/seo';
import { org, reportPath, repoUrl } from '@/lib/shared';
import { numbers, ui } from '@/lib/ui';
import { CopyCommand } from '@/components/copy';
import { StatusBadge } from '@/components/status';
import { DiscordMark, GitHubMark } from '@/components/logo';

const install = 'go install github.com/versatile-sh/vxc/lint/cmd/vxlint@latest';

export function loader({ params }: Route.LoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  return { lang: langOf(params.lang) };
}

export function clientLoader({ params }: Route.ClientLoaderArgs) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  return { lang: langOf(params.lang) };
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
        mainEntity: t.faq.items.map((item) => ({ '@type': 'Question', name: item.q, acceptedAnswer: { '@type': 'Answer', text: item.a } })),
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

function Headline({ lines, level = 2 }: { lines: [string, string]; level?: 1 | 2 }) {
  const Tag = level === 1 ? 'h1' : 'h2';
  return (
    <Tag className={level === 1 ? 'display' : 'headline'}>
      <span className="roman">{lines[0]}</span>
      <span className="answer">{lines[1]}</span>
    </Tag>
  );
}

function seconds(s: number) {
  return `${s.toFixed(3)} s`;
}

export default function Home({ loaderData }: Route.ComponentProps) {
  const lang = loaderData.lang;
  const t = ui[lang];
  const p = prefix(lang);

  return (
    <HomeLayout {...baseOptions(lang)} className="landing">
      <main>
        <section className="hero band">
          <div className="hero-copy">
            <a className="by" href={org.url}>
              {t.hero.by}
            </a>
            <Headline lines={t.hero.lines} level={1} />
            <p className="lead">{t.hero.lead}</p>
            <div className="actions">
              <Link className="button primary" to={`${p}/docs/guide/getting-started`}>
                {t.hero.start}
              </Link>
              <a className="button secondary" href="#numbers">
                {t.hero.numbers}
              </a>
            </div>
            <CopyCommand command={install} label={t.hero.copy} done={t.hero.copied} />
            <p className="note">{t.hero.note}</p>
          </div>
          <Mascot stage={1} eager />
        </section>

        <section className="band split" id="numbers" aria-labelledby="numbers-title">
          <div className="band-head">
            <div id="numbers-title">
              <Headline lines={t.race.lines} />
            </div>
            <p className="lead">{t.race.lead}</p>
            <Mascot stage={3} />
          </div>
          <div className="race">
            {numbers.golangci.map((row) => (
              <figure className="race-row" key={row.corpus}>
                <figcaption>
                  <span className="corpus">{row.corpus}</span>
                  <span className="ratio">{row.ratio}</span>
                </figcaption>
                <div className="bar-line">
                  <span className="bar-label">golangci-lint</span>
                  <span className="bar slow" style={{ ['--w' as string]: '100%' }} />
                  <span className="bar-value">{seconds(row.golangci)}</span>
                </div>
                <div className="bar-line">
                  <span className="bar-label">vxlint</span>
                  <span className="bar fast" style={{ ['--w' as string]: `${Math.max((row.vxlint / row.golangci) * 100, 0.8)}%` }} />
                  <span className="bar-value">{seconds(row.vxlint)}</span>
                </div>
                <p className="cold">
                  {t.race.cold}: golangci-lint {row.coldGolangci}, <strong>{row.cold}</strong>
                </p>
              </figure>
            ))}
            <p className="race-vlint">{t.race.vlint}</p>
            <div className="actions">
              <a className="button secondary" href={reportPath}>
                {t.race.report}
              </a>
              <Link className="quiet" to={`${p}/docs/guide/benchmarks`}>
                {t.race.method}
              </Link>
            </div>
          </div>
        </section>

        <section className="band" aria-labelledby="tools-title">
          <div className="band-head centered">
            <Mascot stage={5} />
            <div id="tools-title">
              <Headline lines={t.grid.lines} />
            </div>
            <p className="lead">{t.grid.lead}</p>
          </div>
          <ul className="tools">
            {t.tools.map((tool) => (
              <li key={tool.id} data-status={tool.status}>
                <Link to={`${p}${tool.href}`}>
                  <span className="tool-name">{tool.name}</span>
                  <span className="tool-what">{tool.what}</span>
                  <StatusBadge status={tool.status} label={t.status[tool.status]} />
                </Link>
              </li>
            ))}
          </ul>
        </section>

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
            <Mascot stage={7} />
          </div>
          <div className="terminal" role="figure" aria-label={t.how.output}>
            <p>{t.how.output}</p>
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

        <section className="band faq" aria-labelledby="faq-title">
          <div id="faq-title">
            <Headline lines={t.faq.lines} />
          </div>
          <div className="faq-list">
            {t.faq.items.map((item) => (
              <details key={item.q}>
                <summary>{item.q}</summary>
                <p>{item.a}</p>
              </details>
            ))}
          </div>
        </section>

        <section className="band closing">
          <Mascot stage={9} />
          <Headline lines={t.close.lines} />
          <p className="lead">{t.close.lead}</p>
          <div className="actions">
            <Link className="button primary" to={`${p}/docs/guide/linter/quickstart`}>
              {t.close.start}
            </Link>
            <a className="button secondary" href={org.discord}>
              <DiscordMark />
              {t.close.discord}
            </a>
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
            {t.tools.slice(0, 4).map((tool) => (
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
      </footer>
    </HomeLayout>
  );
}
