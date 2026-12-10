import { Link } from '@/components/site-link';
import { prefix, type Lang } from '@/lib/i18n';
import { org, repoUrl } from '@/lib/shared';
import { ui } from '@/lib/ui';
import { isToolShown } from '../../src/visibility';
import { FooterWordmark } from './footer-wordmark';
import { BlueskyMark, DiscordMark, GitHubMark, XMark } from './logo';
import { iconButton } from '@/lib/skin';

/** The foot of every page: the brand and its links in framed columns, and on the landing page the oversized wordmark. */
export function SiteFooter({ lang, wordmark = false }: { lang: Lang; wordmark?: boolean }) {
  const t = ui[lang];
  const p = prefix(lang);
  const tools = t.tools.filter((tool) => isToolShown(tool.id));
  return (
    <footer className="site-footer band">
      <div className="frame">
        <div className="cells footer-cells">
          <div className="cell footer-brand">
            <p className="footer-by">
              {t.footer.by} <a href={org.url}>versatile.sh</a>
            </p>
            <p className="footer-by footer-credit">
              {t.footer.gopher}{' '}
              <a href="https://creativecommons.org/licenses/by/4.0/" rel="license">
                CC BY 4.0
              </a>
            </p>
            <div className="socials">
              <a className={iconButton()} href={org.github} aria-label="GitHub" title="GitHub">
                <GitHubMark />
              </a>
              <a className={iconButton()} href={org.discord} aria-label="Discord" title="Discord">
                <DiscordMark />
              </a>
              <a className={iconButton()} href={org.x} aria-label="X" title="X">
                <XMark />
              </a>
              <a className={iconButton()} href={org.bluesky} aria-label="Bluesky" title="Bluesky">
                <BlueskyMark />
              </a>
            </div>
          </div>
          <nav className="cell" aria-label={t.footer.docs}>
            <p>{t.footer.docs}</p>
            <Link to={`${p}/docs/guide`}>{t.nav.guide}</Link>
            <Link to={`${p}/docs/learn/architecture`}>{t.nav.learn}</Link>
            <Link to={`${p}/docs/contribute`}>{t.nav.contribute}</Link>
          </nav>
          <nav className="cell" aria-label={t.footer.tools}>
            <p>{t.footer.tools}</p>
            {tools.map((tool) => (
              <Link key={tool.id} to={`${p}${tool.href}`}>
                {tool.name}
              </Link>
            ))}
          </nav>
          <nav className="cell" aria-label={t.footer.resources}>
            <p>
              <Link to={`${p}/resources`}>{t.footer.resources}</Link>
            </p>
            <Link to={`${p}/docs/guide/benchmarks`}>{t.nav.benchmarks}</Link>
            <Link to={`${p}/docs/guide/benchmark-grid`}>{t.race.gridLink}</Link>
            <Link to={`${p}/docs/guide/releases`}>{t.footer.changelog}</Link>
          </nav>
          <nav className="cell" aria-label={t.footer.project}>
            <p>{t.footer.project}</p>
            <a href={repoUrl}>GitHub</a>
            <Link to={`${p}/sponsor`}>{t.nav.sponsor}</Link>
            <a href={org.discord}>Discord</a>
            <Link to={`${p}/docs/contribute/security`}>{t.footer.security}</Link>
            <a href={`${repoUrl}/blob/main/LICENSE`}>{t.footer.license}</a>
          </nav>
        </div>
        {wordmark ? <FooterWordmark /> : null}
      </div>
    </footer>
  );
}
