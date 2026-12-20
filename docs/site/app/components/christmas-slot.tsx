import { useEffect, useState } from 'react';
import type { Lang } from '@/lib/i18n';

type Scene = typeof import('./christmas-train');

function afterLoad(run: () => void): () => void {
  let cancelled = false;
  let idle = 0;
  const start = () => {
    if (cancelled) return;
    idle = window.setTimeout(run, 200);
  };
  if (document.readyState === 'complete') start();
  else window.addEventListener('load', start, { once: true });
  return () => {
    cancelled = true;
    window.removeEventListener('load', start);
    window.clearTimeout(idle);
  };
}

/** Reserve the train's height during prerender. Load the artwork only for visitors using the theme, once the page has finished loading. */
export function ChristmasSlot({ part, lang }: { part: 'train' | 'ornaments'; lang: Lang }) {
  const [scene, setScene] = useState<Scene>();
  useEffect(() => {
    if (!document.documentElement.hasAttribute('data-christmas')) return;
    let mounted = true;
    const cancel = afterLoad(() => {
      document.documentElement.setAttribute('data-christmas-art', '');
      import('./christmas-train').then((module) => {
        if (mounted) setScene(module);
      }).catch(() => {});
    });
    return () => { mounted = false; cancel(); };
  }, []);

  if (part === 'ornaments') return scene ? <scene.ChristmasOrnaments /> : null;
  return scene ? <scene.ChristmasTrain lang={lang} /> : <div className="christmas-rail" aria-hidden="true" />;
}
