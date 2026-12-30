import type { ComponentProps, ReactNode } from 'react';
import { useLocation, useParams } from 'react-router';
import { useSearchContext } from 'fumadocs-ui/contexts/search';
import { Logo } from '@/components/logo';
import { Button, Icon, KitLink, RoundButton, SiteHeader as Header } from '@/kit';
import { Menu } from '@/kit/popups';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { repoUrl } from '@/lib/shared';
import { ui } from '@/lib/ui';
import { isToolShown } from '../../src/visibility';

const words = {
  en: { search: 'Search', menu: 'Menu', close: 'Close', theme: 'Dark theme', language: 'Language', code: 'Source on GitHub', docs: 'Pages of the docs' },
  'pt-br': { search: 'Buscar', menu: 'Menu', close: 'Fechar', theme: 'Tema escuro', language: 'Idioma', code: 'Código no GitHub', docs: 'Páginas da documentação' },
} satisfies Record<Lang, Record<string, string>>;

/** What the button of the docs menu is called. */
export const docsMenuLabel = (lang: Lang) => words[lang].docs;

const bare = (pathname: string) => pathname.replace(/^\/pt-br(?=\/|$)/, '').replace(/\/+$/, '') || '/';

/** The header of every page, the same element on the first page and in the docs. */
export function SiteHeader({ leading, ...rest }: ComponentProps<'header'> & { leading?: ReactNode }) {
  const lang = langOf(useParams().lang);
  const { nav, tools } = ui[lang];
  const here = bare(useLocation().pathname);
  const { setOpenSearch } = useSearchContext();
  const w = words[lang];
  const way = (path: string, label: string, current: boolean) => ({ href: `${prefix(lang)}${path}`, label, current });
  const numbers = here.startsWith('/docs/guide/benchmark');
  return (
    <Header
      {...rest}
      leading={leading}
      brand={
        <KitLink className="k-brand" href={prefix(lang) || '/'} aria-label="vxc">
          <Logo />
        </KitLink>
      }
      ways={[way('/docs/guide', nav.guide, here.startsWith('/docs') && !numbers), way('/docs/guide/benchmarks', nav.benchmarks, numbers), way('/playground', nav.playground, here === '/playground'), way('/resources', nav.resources, here === '/resources')]}
      words={w}
      tools={
        <>
          <span className="vxc-extra">
            <Menu
              trigger={
                <Button quiet size="small">
                  {nav.tools}
                  <Icon name="caret-down" />
                </Button>
              }
              actions={tools.filter(({ id }) => isToolShown(id)).map(({ id, name, href }) => ({ value: id, label: name, render: <KitLink href={`${prefix(lang)}${href}`} /> }))}
            />
            <RoundButton icon="heart" label={nav.sponsor} href={`${prefix(lang)}/sponsor`} />
          </span>
          <RoundButton icon="magnifying-glass" label={w.search} onClick={() => setOpenSearch(true)} />
        </>
      }
      tongues={[
        { href: here, tag: 'en', name: 'English', short: 'EN', current: lang === 'en' },
        { href: `/pt-br${here === '/' ? '' : here}`, tag: 'pt-BR', name: 'Português', short: 'PT', current: lang === 'pt-br' },
      ]}
      code={repoUrl}
      action={here === '/' ? undefined : { href: `${prefix(lang)}/docs/guide/getting-started`, label: ui[lang].hero.install }}
    />
  );
}
