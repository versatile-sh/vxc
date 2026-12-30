import { useParams } from 'react-router';
import type { Route } from './+types/resources';
import { PageShell } from '@/components/page-shell';
import { Clay, Icon, KitLink, PageHead } from '@/kit';
import { clay } from '@/kit/clay-pieces';
import { corpora } from '@/lib/corpora';
import { langOf, prefix, type Lang } from '@/lib/i18n';
import { seo } from '@/lib/seo';
import { ui } from '@/lib/ui';

export function meta({ params }: Route.MetaArgs) {
  const lang: Lang = langOf(params.lang);
  const t = ui[lang].resources;
  return seo({ lang, path: '/resources', title: t.seoTitle, description: t.description, crumbs: [{ name: t.title, path: '/resources' }] });
}

type Item = { name: string; what: string; href: string };

function Shelf({ title, say, items, lang }: { title: string; say?: string; items: Item[]; lang: Lang }) {
  const { external } = ui[lang].resources;
  return (
    <section className="vxc-shelf">
      <h2>{title}</h2>
      {say ? <p>{say}</p> : null}
      <ul>
        {items.map(({ name, what, href }) => {
          const outside = href.startsWith('http');
          return (
            <li key={href}>
              <KitLink href={outside ? href : `${prefix(lang)}${href}`}>
                <b>
                  {name}
                  {outside ? <Icon name="arrow-up-right" /> : null}
                  {outside ? <span className="k-hidden"> ({external})</span> : null}
                </b>
                <span>{what}</span>
              </KitLink>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

export default function Resources() {
  const lang = langOf(useParams().lang);
  const t = ui[lang].resources;
  return (
    <PageShell>
      <div className="k-wide">
        <div className="vxc-sign">
          <Clay piece={clay.signpost} size="clamp(6rem, 10vw, 8rem)" first arrives />
          <PageHead name={t.lines.join(' ')} say={t.lead} />
        </div>
        <div className="vxc-shelves">
          {t.groups.map(({ title, items }) => (
            <Shelf key={title} title={title} items={items} lang={lang} />
          ))}
          <Shelf title={t.repositories.title} say={t.repositories.what} items={corpora.map(({ name, repo, description }) => ({ name, what: description[lang], href: repo }))} lang={lang} />
        </div>
      </div>
    </PageShell>
  );
}
