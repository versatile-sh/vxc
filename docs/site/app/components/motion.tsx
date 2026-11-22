import Lenis from 'lenis';
import { useEffect, useRef } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { aimIris, canIris, pageLink, pointOf } from '@/lib/iris';

function pointsToThisPageTop(event: MouseEvent): boolean {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return false;
  const link = event.target instanceof Element ? event.target.closest('a') : null;
  const href = link?.getAttribute('href');
  if (!link || !href || link.getAttribute('target')) return false;
  const url = new URL(href, window.location.href);
  if (url.origin !== window.location.origin || url.pathname !== window.location.pathname) return false;
  return url.hash === '' || url.hash === '#top';
}

/** Elements that scroll on their own: the wheel over them scrolls them, never the page. */
export const OWN_SCROLL = '[data-lenis-prevent], #nd-sidebar, #nd-sidebar-mobile, #nd-toc, pre, .table-scroll, .tools-popover, .site-menu, [role="dialog"]';

/** Whether Lenis must leave a wheel or touch event on node to the browser. */
export function ownScroll(node: HTMLElement): boolean {
  return typeof node.closest === 'function' && node.closest(OWN_SCROLL) !== null;
}

/** Eases wheel scrolling and anchor jumps and opens every page reached by a link at its top: versatile.sh's smooth-scroll.tsx at a0c3c7f on React Router. */
export function SmoothScroll() {
  const { pathname } = useLocation();
  const lenis = useRef<Lenis | null>(null);
  const arrived = useRef(false);

  useEffect(() => {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const header = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--site-header')) * 16 || 76;
    const instance = new Lenis({ autoRaf: true, lerp: 0.09, anchors: { offset: -(header + 16) }, prevent: ownScroll });
    lenis.current = instance;
    return () => {
      instance.destroy();
      lenis.current = null;
    };
  }, []);

  useEffect(() => {
    function toTop(event: MouseEvent) {
      if (!pointsToThisPageTop(event)) return;
      event.preventDefault();
      if (lenis.current) lenis.current.scrollTo(0, { duration: 1.3 });
      else window.scrollTo(0, 0);
    }
    document.addEventListener('click', toTop, true);
    return () => document.removeEventListener('click', toTop, true);
  }, []);

  useEffect(() => {
    if (!arrived.current) {
      arrived.current = true;
      return;
    }
    if (window.location.hash) return;
    window.scrollTo(0, 0);
    lenis.current?.scrollTo(0, { immediate: true, force: true });
  }, [pathname]);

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

/** Marks its box with data-inview while it is on screen, so CSS runs its motion only then: versatile.sh's in-view.tsx at a0c3c7f. */
export function InView({ className, children }: { className?: string; children: React.ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const node = box.current;
    if (!node) return;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry?.isIntersecting) {
          node.dataset.inview = 'true';
          observer.disconnect();
        } else node.dataset.inview = 'false';
      },
      { threshold: 0.15 },
    );
    observer.observe(node);
    return () => observer.disconnect();
  }, []);
  return (
    <div ref={box} className={className}>
      {children}
    </div>
  );
}
