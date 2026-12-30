import { useEffect } from 'react';
import { useLocation, useNavigation } from 'react-router';

/** The hash a plain click follows within this page ('' for the top), or null when it leaves the page. */
export function samePageHash(event: MouseEvent): string | null {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return null;
  const link = event.target instanceof Element ? event.target.closest('a') : null;
  const href = link?.getAttribute('href');
  if (!link || !href || link.getAttribute('target') || link.hasAttribute('download')) return null;
  const url = new URL(href, window.location.href);
  if (url.origin !== window.location.origin || url.pathname !== window.location.pathname) return null;
  return url.hash === '#top' ? '' : url.hash;
}

/** The element a hash names, or null. */
function anchorOf(hash: string): HTMLElement | null {
  try {
    return document.getElementById(decodeURIComponent(hash.slice(1)));
  } catch {
    return null;
  }
}

/** Takes a same-page link as one scroll to its place, smooth unless the visitor asks for less motion; the scroll margin of the target keeps it under the sticky header. */
export function AnchorScroll() {
  useEffect(() => {
    function toPlace(event: MouseEvent) {
      const hash = samePageHash(event);
      if (hash === null) return;
      const behavior = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth';
      if (hash === '') {
        event.preventDefault();
        window.scrollTo({ top: 0, behavior });
        return;
      }
      const target = anchorOf(hash);
      if (!target) return;
      event.preventDefault();
      window.history.replaceState(window.history.state, '', hash);
      if (!target.hasAttribute('tabindex')) target.tabIndex = -1;
      target.focus({ preventScroll: true });
      target.scrollIntoView({ behavior, block: 'start' });
    }
    document.addEventListener('click', toPlace, true);
    return () => document.removeEventListener('click', toPlace, true);
  }, []);

  return null;
}
