import { crownPath, cutLine, meetsEdges, poses, reachOf, roomOf, STRIP, widened, type Pose } from '@/lib/brim';
import { paperFall } from '@/lib/paper-fall';
import './hat.css';

const SETTLES_MS = 420;
const SAWS_MS = 700;

const element = (tag: string, className: string, ...inside: Node[]) => {
  const node = document.createElement(tag);
  node.className = className;
  node.append(...inside);
  return node;
};

const half = () => element('span', 'vxc-half', element('i', ''));

function putOn(holder: Element, pose: Pose) {
  const brim = element('span', 'vxc-brim', element('i', 'vxc-teeth'), element('i', 'vxc-teeth'), half(), half(), element('i', 'vxc-gleam'));
  brim.style.left = `${(pose.middle[0] / pose.width) * 100}%`;
  brim.style.top = `${(pose.middle[1] / pose.height) * 100}%`;
  brim.style.rotate = `${-pose.lean}deg`;
  brim.style.scale = `1 ${pose.thick}`;
  brim.style.setProperty('--px', `calc(var(--rider) * ${pose.length / pose.width / STRIP})`);
  const crown = holder.querySelector('img')!.cloneNode() as HTMLImageElement;
  crown.className = 'vxc-crown';
  crown.style.clipPath = crownPath(pose);
  holder.append(brim, crown);
  return () => [brim, crown].forEach((node) => node.remove());
}

/** A hat with a memory of its own, which lasts until the page is loaded again. Worn, it has a brim that grows at each return, and a way to take the brim off. */
export function makeHat() {
  let wide = 1;
  let fell = false;
  return (runner: HTMLElement) => {
    const brims = fell ? [] : (['rides', 'waits'] as const).map((name) => putOn(runner.querySelector(`.vxc-${name} > span`)!, poses[name]));
    let next: ReturnType<typeof setTimeout> | undefined;
    let clearPaper: (() => void) | undefined;
    const room = () => roomOf(poses.waits, runner.getBoundingClientRect(), (runner.closest('main') ?? document.body).getBoundingClientRect());
    const roll = () => {
      const reach = reachOf(wide, room());
      runner.style.setProperty('--left', `${reach.left}`);
      runner.style.setProperty('--right', `${reach.right}`);
    };
    const takeOff = () => {
      clearTimeout(next);
      window.removeEventListener('resize', roll);
      brims.splice(0).forEach((off) => off());
      delete runner.dataset['saw'];
    };
    const cut = () => {
      if (document.visibilityState === 'hidden') return;
      clearPaper = paperFall([cutLine(poses.waits, runner.getBoundingClientRect(), window.innerWidth)]);
      if (!clearPaper) return;
      wide = 1;
      fell = true;
      takeOff();
    };
    const grow = () => {
      if (fell) return;
      clearTimeout(next);
      const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
      wide = widened(wide, room());
      roll();
      if (!meetsEdges(wide, room())) return;
      const saw = () => {
        runner.dataset['saw'] = '';
        if (!still) next = setTimeout(cut, SAWS_MS);
      };
      if (still) saw();
      else next = setTimeout(saw, SETTLES_MS);
    };
    if (!fell) {
      roll();
      void runner.offsetWidth;
      window.addEventListener('resize', roll);
    }
    return {
      grow,
      off: () => {
        takeOff();
        clearPaper?.();
      },
    };
  };
}

/** The hat of the platypus of this page. */
export const wearHat = makeHat();
