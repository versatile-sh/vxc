import { Family, SiteFooter as Footer } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { prefix, type Lang } from '@/lib/i18n';
import { PHRASE } from '@/lib/phrase';
import { org, repoUrl } from '@/lib/shared';
import { ui } from '@/lib/ui';
import { isToolShown } from '../../src/visibility';

/** The foot of every page: who makes it, where everything is, the other products and the phrase of the site. */
export function SiteFooter({ lang }: { lang: Lang }) {
  const { footer, nav, tools, race } = ui[lang];
  const way = (path: string, label: string) => ({ href: path.startsWith('http') ? path : `${prefix(lang)}${path}`, label });
  return (
    <Footer
      say={
        <p>
          {footer.by.replace('versatile.sh.', '')}
          <a href={org.url}>versatile.sh</a>
        </p>
      }
      round={[
        { href: org.github, icon: 'github-logo', label: 'GitHub' },
        { href: org.discord, icon: 'discord-logo', label: 'Discord' },
        { href: org.x, icon: 'x-logo', label: 'X' },
        { href: org.bluesky, icon: 'butterfly', label: 'Bluesky' },
      ]}
      columns={[
        { title: footer.docs, ways: [way('/docs/guide', nav.guide), way('/docs/learn/architecture', nav.learn), way('/docs/contribute', nav.contribute)] },
        { title: footer.tools, ways: tools.filter(({ id }) => isToolShown(id)).map(({ href, name }) => way(href, name)) },
        { title: footer.resources, ways: [way('/resources', nav.resources), way('/docs/guide/benchmarks', nav.benchmarks), way('/docs/guide/benchmark-grid', race.gridLink), way('/docs/guide/releases', footer.changelog)] },
        { title: footer.project, ways: [way(`${repoUrl}/blob/main/LICENSE`, footer.license), way('/sponsor', nav.sponsor), way('/docs/contribute/security', footer.security)] },
      ]}
      outline={PHRASE.site}
    >
      <Family lang={lang === 'en' ? 'en' : 'pt'} pieces={{ versatile: clay.ballTiny, live: clay.cameraTiny, mitoshi: clay.binocularsTiny }} />
    </Footer>
  );
}
