import { useEffect, useRef, useState, type ComponentProps } from 'react';
import { useLocation, useParams } from 'react-router';
import { Link } from '@/components/site-link';
import { ChevronDown, Menu, Search, X } from 'lucide-react';
import { useSearchContext } from 'fumadocs-ui/contexts/search';
import { SidebarTrigger } from 'fumadocs-ui/layouts/notebook/slots/sidebar';
import { BlueskyMark, DiscordMark, GitHubMark, Logo, XMark } from '@/components/logo';
import { ThemeToggle } from '@/components/theme-toggle';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { org, repoUrl } from '@/lib/shared';
import { ui } from '@/lib/ui';
import { badge, button, iconButton } from '@/lib/skin';

const words: Record<Lang, { search: string; menu: string; close: string; sidebar: string; theme: string; other: string; otherLabel: string }> = {
  en: { search: 'Search', menu: 'Open the menu', close: 'Close the menu', sidebar: 'Open the docs menu', theme: 'Switch the theme', other: 'PT', otherLabel: 'Ler em português' },
  'pt-br': { search: 'Buscar', menu: 'Abrir o menu', close: 'Fechar o menu', sidebar: 'Abrir o menu da documentação', theme: 'Trocar o tema', other: 'EN', otherLabel: 'Read in English' },
};

function otherLanguage(pathname: string, lang: Lang): string {
  if (lang === 'pt-br') return pathname.replace(/^\/pt-br(?=\/|$)/, '') || '/';
  return `/pt-br${pathname === '/' ? '' : pathname}`;
}

function ToolsMenu({ lang, onPick }: { lang: Lang; onPick?: () => void }) {
  const t = ui[lang];
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const away = (event: PointerEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const key = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false);
    };
    document.addEventListener('pointerdown', away);
    document.addEventListener('keydown', key);
    return () => {
      document.removeEventListener('pointerdown', away);
      document.removeEventListener('keydown', key);
    };
  }, [open]);
  return (
    <div className="tools-menu" ref={box} data-open={open || undefined}>
      <button type="button" className="site-nav-link" aria-expanded={open} aria-haspopup="true" onClick={() => setOpen((v) => !v)}>
        {t.nav.tools}
        <ChevronDown aria-hidden="true" className="menu-chevron" />
      </button>
      <ul className="tools-popover bubble" hidden={!open}>
        {t.tools.map((tool) => (
          <li key={tool.id}>
            <Link
              className="bubble"
              to={`${prefix(lang)}${tool.href}`}
              onClick={() => {
                setOpen(false);
                onPick?.();
              }}
            >
              <span className="tools-name">
                {tool.name}
                {tool.status === 'preview' ? <span className={`${badge('planned')} status-badge`}>{t.status.preview}</span> : null}
              </span>
              <span className="tools-what">{tool.what}</span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

function NavLinks({ lang, onPick }: { lang: Lang; onPick?: () => void }) {
  const t = ui[lang];
  const p = prefix(lang);
  const { pathname } = useLocation();
  const active = (path: string, nested = false) => (nested ? pathname.startsWith(`${p}${path}`) : pathname === `${p}${path}`) || undefined;
  return (
    <>
      <Link className="site-nav-link" data-active={active('/docs/guide')} to={`${p}/docs/guide`} onClick={onPick}>
        {t.nav.guide}
      </Link>
      <ToolsMenu lang={lang} onPick={onPick} />
      <Link className="site-nav-link" data-active={active('/docs/guide/benchmarks')} to={`${p}/docs/guide/benchmarks`} onClick={onPick}>
        {t.nav.benchmarks}
      </Link>
      <Link className="site-nav-link" data-active={active('/resources')} to={`${p}/resources`} onClick={onPick}>
        {t.nav.resources}
      </Link>
      <Link className="site-nav-link" data-active={active('/sponsor')} to={`${p}/sponsor`} onClick={onPick}>
        {t.nav.sponsor}
      </Link>
      <Link className="site-nav-link" data-active={active('/playground')} to={`${p}/playground`} onClick={onPick}>
        {t.nav.playground}
      </Link>
    </>
  );
}

/** The one header of the site, the same element on the landing and every docs page, so nothing moves between them. */
export function SiteHeader({ docs = false, ...props }: ComponentProps<'header'> & { docs?: boolean }) {
  const lang = langOf(useParams().lang);
  const w = words[lang];
  const { pathname } = useLocation();
  const { setOpenSearch } = useSearchContext();
  const [menu, setMenu] = useState(false);
  return (
    <header {...props} className="site-header" data-docs={docs || undefined}>
      <div className="site-header-inner">
        <div className="site-brand">
          {docs ? <SidebarTrigger className={`${iconButton()} site-icon site-sidebar-trigger`} aria-label={w.sidebar} /> : null}
          <Link to={prefix(lang) || '/'} aria-label="vxc">
            <Logo />
          </Link>
        </div>
        <nav className="site-nav" aria-label={ui[lang].nav.guide}>
          <NavLinks lang={lang} />
        </nav>
        <div className="site-tools">
          <button type="button" className={`${iconButton()} site-icon`} aria-label={w.search} onClick={() => setOpenSearch(true)}>
            <Search aria-hidden="true" />
          </button>
          <a className={`${iconButton()} site-icon site-wide`} href={org.discord} aria-label="Discord" title="Discord">
            <DiscordMark />
          </a>
          <a className={`${iconButton()} site-icon site-wide`} href={repoUrl} aria-label="GitHub" title="GitHub">
            <GitHubMark />
          </a>
          <a className={`${iconButton()} site-icon site-wide site-xl`} href={org.x} aria-label="X" title="X">
            <XMark />
          </a>
          <a className={`${iconButton()} site-icon site-wide site-xl`} href={org.bluesky} aria-label="Bluesky" title="Bluesky">
            <BlueskyMark />
          </a>
          <Link className={`${button({ variant: 'quiet', size: 'sm' })} site-lang site-wide`} to={otherLanguage(pathname, lang)} hrefLang={lang === 'en' ? 'pt-BR' : 'en'} aria-label={w.otherLabel} title={w.otherLabel}>
            {w.other}
          </Link>
          <span className="site-wide">
            <ThemeToggle label={w.theme} />
          </span>
          <button type="button" className={`${iconButton()} site-icon site-menu-button`} aria-expanded={menu} aria-label={menu ? w.close : w.menu} onClick={() => setMenu((v) => !v)}>
            {menu ? <X aria-hidden="true" /> : <Menu aria-hidden="true" />}
          </button>
        </div>
      </div>
      <div className="site-menu" hidden={!menu}>
        <NavLinks lang={lang} onPick={() => setMenu(false)} />
        <div className="site-menu-row">
          <a className={`${iconButton()} site-icon`} href={org.discord} aria-label="Discord">
            <DiscordMark />
          </a>
          <a className={`${iconButton()} site-icon`} href={repoUrl} aria-label="GitHub">
            <GitHubMark />
          </a>
          <a className={`${iconButton()} site-icon`} href={org.x} aria-label="X">
            <XMark />
          </a>
          <a className={`${iconButton()} site-icon`} href={org.bluesky} aria-label="Bluesky">
            <BlueskyMark />
          </a>
          <Link className={`${button({ variant: 'quiet', size: 'sm' })} site-lang`} to={otherLanguage(pathname, lang)} aria-label={w.otherLabel}>
            {w.other}
          </Link>
          <ThemeToggle label={w.theme} />
        </div>
      </div>
    </header>
  );
}

/** The header slot of the docs layout. */
export function DocsHeader(props: ComponentProps<'header'>) {
  return <SiteHeader {...props} docs />;
}
