import { ChevronDown } from 'lucide-react';
import { uiTranslations } from 'fumadocs-ui/i18n';
import type { BaseLayoutProps } from 'fumadocs-ui/layouts/shared';
import { BlueskyMark, DiscordMark, GitHubMark, Logo, XMark } from '@/components/logo';
import { ThemeToggle } from '@/components/theme-toggle';
import { i18n, prefix, type Lang } from './i18n';
import { org, repoUrl } from './shared';
import { pick, ui } from './ui';
import { badge } from './skin';

export const translations = i18n
  .translations()
  .extend(uiTranslations())
  .add({
    en: { displayName: 'English' },
    'pt-br': {
      displayName: 'Português (Brasil)',
      'Search(search trigger)': 'Buscar',
      'Search(search dialog)': 'Buscar',
      'No results found(search dialog)': 'Nada encontrado',
      'Search failed(search dialog)': 'A busca falhou',
      'On this page(table of contents)': 'Nesta página',
      'No Headings(table of contents)': 'Sem títulos',
      'Table of Contents(inline table of contents)': 'Índice',
      'Choose a language(language switcher)': 'Escolha um idioma',
      'Language(language switcher)': 'Idioma',
      'Next Page(pagination)': 'Próxima',
      'Previous Page(pagination)': 'Anterior',
      'Last updated on(page footer)': 'Atualizado em',
      'Theme(site menu)': 'Tema',
      'Hide Sidebar(sidebar)': 'Esconder o menu',
      'Show Sidebar(sidebar)': 'Mostrar o menu',
      'Skip to Content(skip link)': 'Ir para o conteúdo',
      'Page Not Found(404 not found page)': 'Página não encontrada',
      'Back to Home(404 not found page)': 'Voltar para o início',
    },
  });

export function baseOptions(lang: Lang = 'en'): BaseLayoutProps {
  const t = pick(ui, lang);
  const p = prefix(lang);
  return {
    nav: { title: <Logo />, url: p || '/' },
    links: [
      { text: t.nav.guide, url: `${p}/docs/guide`, active: 'url', on: 'nav' },
      {
        type: 'menu',
        on: 'nav',
        text: (
          <span className="menu-trigger">
            {t.nav.tools}
            <ChevronDown aria-hidden="true" className="menu-chevron" />
          </span>
        ),
        items: t.tools.map((tool) => ({
          text:
            tool.status === 'preview' ? (
              <span className="tools-name">
                {tool.name}
                <span className={`${badge('planned')} status-badge`}>{t.status.preview}</span>
              </span>
            ) : (
              tool.name
            ),
          description: tool.what,
          url: `${p}${tool.href}`,
        })),
      },
      { text: t.nav.benchmarks, url: `${p}/docs/guide/benchmarks`, active: 'url', on: 'nav' },
      { text: t.nav.resources, url: `${p}/resources`, active: 'url', on: 'nav' },
      { text: t.nav.sponsor, url: `${p}/sponsor`, active: 'url', on: 'nav' },
      { text: t.nav.playground, url: `${p}/playground`, active: 'url', on: 'nav' },
      { type: 'icon', url: org.discord, external: true, label: 'Discord', text: 'Discord', icon: <DiscordMark />, on: 'nav' },
      { type: 'icon', url: repoUrl, external: true, label: 'GitHub', text: 'GitHub', icon: <GitHubMark />, on: 'nav' },
      { type: 'icon', url: org.x, external: true, label: 'X', text: 'X', icon: <XMark />, on: 'nav' },
      { type: 'icon', url: org.bluesky, external: true, label: 'Bluesky', text: 'Bluesky', icon: <BlueskyMark />, on: 'nav' },
    ],
    themeSwitch: { component: <ThemeToggle label={lang === 'en' ? 'Switch the theme' : 'Trocar o tema'} /> },
    i18n: true,
  };
}
