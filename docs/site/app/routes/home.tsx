import { lazy, Suspense } from 'react';
import type { Route } from './+types/home';
import { CorpusText } from '@/components/corpus-link';
import { PageShell } from '@/components/page-shell';
import { Hero } from '@/home/hero';
import { Install } from '@/home/install';
import { Same } from '@/home/same';
import { Tools } from '@/home/tools';
import '@/home/hero.css';
import '@/home/home.css';
import { Fold, Part } from '@/kit';
import { readAcceptance } from '@/lib/acceptance';
import { corpusRefs } from '@/lib/bench';
import { buildHeroCard } from '@/lib/hero-card';
import { homeCopy } from '@/lib/home-copy';
import { langOf, type Lang } from '@/lib/i18n';
import { buildRace, buildSavings } from '@/lib/race';
import { seo, softwareApplication } from '@/lib/seo';
import { withGo } from '@/lib/shared';
import { buildStrip } from '@/lib/strip';
import { ui } from '@/lib/ui';
import { isToolListed, isToolShown } from '../../src/visibility';

const MonthOfWaiting = lazy(() => import('@/home/savings').then((part) => ({ default: part.MonthOfWaiting })));

export function loader({ params }: Pick<Route.LoaderArgs, 'params'>) {
  if (params.lang && params.lang !== 'pt-br') throw new Response('Not found', { status: 404 });
  const lang = langOf(params.lang);
  const acceptance = readAcceptance();
  const race = buildRace(undefined, lang);
  const strip = buildStrip({ acceptance, race, shown: isToolShown });
  const direct = acceptance.parity.paths.find(({ path }) => path === 'vxc-readthrough');
  return {
    lang,
    races: buildHeroCard({ acceptance, strip, race }).tabs,
    same: direct && { total: acceptance.parity.repos, identical: direct.identical, known: direct.known, different: direct.different + direct.failed },
    savings: buildSavings(undefined, lang),
    refs: corpusRefs(),
  };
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

export default function Home({ loaderData }: Pick<Route.ComponentProps, 'loaderData'>) {
  const { lang, races, same, savings, refs } = loaderData;
  const t = ui[lang];
  const words = homeCopy[lang];
  return (
    <PageShell>
      <Hero lang={lang} words={words} races={races} />
      <div className="k-wide">
        <Suspense>
          <Tools tools={t.tools.filter(({ id }) => isToolListed(id))} lang={lang} words={words.tools} />
        </Suspense>
        <Suspense>{same ? <Same data={same} lang={lang} words={words.same} /> : null}</Suspense>
        <Suspense>
          <MonthOfWaiting data={savings} lang={lang} words={words.savings} />
        </Suspense>
        <Suspense>
          <Part id="questions" title={words.questions.title} at="start" className="vxc-questions">
            <div>
              {t.faq.items.map((item) => (
                <Fold key={item.q} title={item.q}>
                  <p>
                    <CorpusText refs={refs} lang={lang} text={withGo(item.a)} />
                  </p>
                </Fold>
              ))}
            </div>
          </Part>
        </Suspense>
        <Suspense>
          <Install lang={lang} words={words} />
        </Suspense>
      </div>
    </PageShell>
  );
}
