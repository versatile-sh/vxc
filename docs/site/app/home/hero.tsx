import { Button, Command, FirstWords, Lines } from '@/kit';
import type { HeroTab } from '@/lib/hero-card';
import type { HomeCopy } from '@/lib/home-copy';
import { prefix, type Lang } from '@/lib/i18n';
import { installCommand } from '@/lib/shared';
import { Race } from './race';

/** The first screen: what vxc does, how to install it, and the race that proves it. */
export function Hero({ lang, words, races }: { lang: Lang; words: HomeCopy; races: HeroTab[] }) {
  return (
    <section className="vxc-hero k-wide">
      <FirstWords>{words.first}</FirstWords>
      <h1 className="k-hero-title">
        <Lines of={words.title} stroke />
      </h1>
      <p className="k-lead">{words.lead}</p>
      <div className="vxc-hero-ways">
        <Button main size="large" href={`${prefix(lang)}/docs/guide/getting-started`}>
          {words.start}
        </Button>
        <Command text={installCommand} copy={words.install.copy} copied={words.install.copied} />
      </div>
      <Race races={races} lang={lang} words={words.race} />
    </section>
  );
}
