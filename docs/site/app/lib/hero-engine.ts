import { type HatSpec, LIFT, type Scene, type Spring, cssTransform, groundedPose, stackPose, stepSpring } from './hero-stack';

/** The elements the engine moves: the stage, the figure, one box per hat (the origin of each is the hat's own point), one hit box per hat that follows the hat's sway but never its lift, one chip, leader and dot per hat. */
export type HeroParts = {
  stage: HTMLElement;
  body: HTMLElement;
  halo: HTMLElement | null;
  hats: readonly HTMLElement[];
  hits: readonly HTMLElement[];
  chips: readonly HTMLElement[];
  leaders: readonly HTMLElement[];
  dots: readonly HTMLElement[];
};

export type HeroEngine = { hover: (index: number | null) => void; dispose: () => void };

/** Runs the hero: writes only `transform` and `opacity` of the figure, the hats, the leaders and the dots once per frame, from the pure pose in `hero-stack`; with `animate` off it places the final pose once. It pauses while the stage is off screen or the tab is hidden. */
export function startHeroEngine(parts: HeroParts, specs: readonly HatSpec[], scene: Scene, animate: boolean): HeroEngine {
  const { stage, body, halo, hats, hits, chips, leaders, dots } = parts;
  const crown = specs.findIndex((spec) => spec.kind === 'top');
  const springs: Spring[] = specs.map(() => ({ value: 0, velocity: 0 }));
  const targets = specs.map(() => 0);
  const shown = specs.map(() => true);
  const landed = specs.map(() => false);
  const blocked = specs.map(() => false);
  let scalePx = 1;
  let anchors: Array<{ x: number; y: number }> = [];
  let time = 0;
  let last = 0;
  let frame = 0;
  let started = false;
  let onScreen = !animate;

  const measure = () => {
    const box = stage.getBoundingClientRect();
    scalePx = box.width / scene.width;
    anchors = chips.map((chip) => {
      const rect = chip.getBoundingClientRect();
      return { x: rect.left - box.left, y: rect.top - box.top + rect.height / 2 };
    });
  };

  const place = () => {
    const pose = stackPose(specs, { time, lifts: springs.map((spring) => spring.value), animate });
    const ground = groundedPose(specs, { time, lifts: [], animate });
    body.style.transform = cssTransform(pose.body, scene);
    pose.hats.forEach((hat, index) => {
      const element = hats[index]!;
      element.style.transform = cssTransform(hat.matrix, scene);
      hits[index]!.style.transform = cssTransform(ground.hats[index]!.matrix, scene);
      if (shown[index] !== hat.visible) {
        shown[index] = hat.visible;
        element.style.opacity = hat.visible ? '' : '0';
        if (index === crown && halo) halo.style.opacity = hat.visible ? '' : '0';
      }
      if (index === crown && halo) halo.style.transform = cssTransform(hat.matrix, scene);
      const done = hat.visible && hat.fall === 0;
      if (blocked[index] === done) {
        blocked[index] = !done;
        hits[index]!.dataset.off = String(!done);
      }
      if (landed[index] !== done) {
        landed[index] = done;
        leaders[index]!.dataset.on = String(done);
        dots[index]!.dataset.on = String(done);
      }
      const anchor = anchors[index];
      if (!anchor) return;
      const fromX = (hat.tip.x - scene.left) * scalePx;
      const fromY = (hat.tip.y - scene.top) * scalePx;
      const dx = anchor.x - fromX;
      const dy = anchor.y - fromY;
      leaders[index]!.style.transform = `translate(${fromX.toFixed(2)}px, ${fromY.toFixed(2)}px) rotate(${((Math.atan2(dy, dx) * 180) / Math.PI).toFixed(3)}deg) scaleX(${Math.hypot(dx, dy).toFixed(2)})`;
      dots[index]!.style.transform = `translate(${fromX.toFixed(2)}px, ${fromY.toFixed(2)}px)`;
    });
  };

  const tick = (now: number) => {
    frame = requestAnimationFrame(tick);
    const dt = last ? Math.min(0.05, (now - last) / 1000) : 1 / 60;
    last = now;
    time += dt;
    springs.forEach((spring, index) => stepSpring(spring, targets[index]!, dt));
    place();
  };

  const sync = () => {
    const running = animate && started && onScreen && !document.hidden;
    if (running && !frame) {
      last = 0;
      frame = requestAnimationFrame(tick);
    }
    if (!running && frame) {
      cancelAnimationFrame(frame);
      frame = 0;
    }
  };

  const begin = () => {
    if (started) return;
    started = true;
    measure();
    place();
    stage.dataset.phase = 'live';
    sync();
  };

  const size = new ResizeObserver(() => {
    measure();
    if (started && !frame) place();
  });
  size.observe(stage);
  chips.forEach((chip) => size.observe(chip));

  const view = new IntersectionObserver((entries) => {
    onScreen = entries[entries.length - 1]?.isIntersecting ?? true;
    if (onScreen) begin();
    sync();
  });
  if (animate) view.observe(stage);
  else begin();
  document.addEventListener('visibilitychange', sync);

  return {
    hover(index) {
      specs.forEach((_, i) => {
        const on = i === index;
        targets[i] = animate && on ? LIFT.distance : 0;
        for (const element of [hats[i]!, chips[i]!, leaders[i]!, dots[i]!]) element.dataset.hover = String(on);
      });
      stage.dataset.hovered = index === null ? '' : String(index);
    },
    dispose() {
      if (frame) cancelAnimationFrame(frame);
      frame = 0;
      size.disconnect();
      view.disconnect();
      document.removeEventListener('visibilitychange', sync);
    },
  };
}
