import { useParams } from 'react-router';
import { langOf } from '@/lib/i18n';
import { button } from '@/lib/skin';

const label = { en: 'Skip to content', 'pt-br': 'Pular para o conteúdo' } as const;

/** First focusable element of every page: moves focus to the main landmark. */
export function SkipLink() {
  const lang = langOf(useParams().lang);
  return (
    <a
      className={`skip-link ${button({ size: 'sm' })}`}
      href="#main"
      onClick={(event) => {
        const main = document.getElementById('main') ?? document.getElementById('nd-page') ?? document.querySelector('main');
        if (!main) return;
        event.preventDefault();
        main.setAttribute('tabindex', '-1');
        main.focus();
      }}
    >
      {label[lang]}
    </a>
  );
}
