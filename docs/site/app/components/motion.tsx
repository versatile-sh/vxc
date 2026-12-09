import { useEffect } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { aimIris, canIris, pageLink, pointOf } from '@/lib/iris';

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

/** Opens every page reached by a link of this site as an iris from the point of the click: versatile.sh's page-transitions.tsx at a0c3c7f on React Router's view transitions. */
export function PageTransitions() {
  const navigate = useNavigate();

  useEffect(() => {
    function open(event: MouseEvent) {
      const target = pageLink(event);
      if (!target || !canIris()) return;
      event.preventDefault();
      aimIris(document.documentElement, pointOf(event, target.link), window.innerWidth, window.innerHeight);
      void navigate(`${target.url.pathname}${target.url.search}${target.url.hash}`, { viewTransition: true });
    }
    document.addEventListener('click', open, true);
    return () => document.removeEventListener('click', open, true);
  }, [navigate]);

  return null;
}

const NAVIGATION_KEYS = new Set(['Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageUp', 'PageDown']);

/** Records on html[data-input] whether the visitor uses a pointer or the keyboard, so only the keyboard draws a focus outline: versatile.sh's input-modality.tsx at a0c3c7f. */
export function InputModality() {
  useEffect(() => {
    const root = document.documentElement;
    function pointer() {
      root.dataset.input = 'pointer';
    }
    function keyboard(event: KeyboardEvent) {
      if (NAVIGATION_KEYS.has(event.key)) root.dataset.input = 'keyboard';
    }
    document.addEventListener('pointerdown', pointer, true);
    document.addEventListener('keydown', keyboard, true);
    return () => {
      document.removeEventListener('pointerdown', pointer, true);
      document.removeEventListener('keydown', keyboard, true);
    };
  }, []);

  return null;
}

const LIGHTS = '.page-light, .light-beam';
const LIT = '.lit-by';

/** Keeps every light off, and what it lights dim, until first seen, so both flicker on in front of the visitor: versatile.sh's light-switch.tsx at a0c3c7f. */
export function LightSwitch() {
  const { pathname } = useLocation();

  useEffect(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!(entry.target instanceof HTMLElement)) continue;
          const lit = entry.target.closest('section')?.querySelectorAll<HTMLElement>(LIT) ?? [];
          for (const element of [entry.target, ...lit]) {
            if (entry.isIntersecting) delete element.dataset.light;
            else element.dataset.light = 'off';
          }
          if (entry.isIntersecting) observer.unobserve(entry.target);
        }
      },
      { rootMargin: '0px 0px -12% 0px' },
    );
    document.querySelectorAll(LIGHTS).forEach((light) => observer.observe(light));
    return () => observer.disconnect();
  }, [pathname]);

  return null;
}

/** The light over the top of every page; each page gets a new one, so it flickers on as the page opens, as versatile.sh's heroes do. */
export function PageLight() {
  const { pathname } = useLocation();
  return <div key={pathname} className="page-light" aria-hidden="true" />;
}
