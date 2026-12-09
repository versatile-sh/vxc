import { type CSSProperties, useEffect, useMemo, useRef, useState } from 'react';
import { Link } from 'react-router';
import body from '@/assets/mascot/vx-platypus-body.webp';
import { hatBox, hatShapes, hatSilhouette } from '@/lib/hero-hat-art';
import { type HeroEngine, startHeroEngine } from '@/lib/hero-engine';
import { BODY, cssTransform, hatSpecs, sceneOf, stackPose } from '@/lib/hero-stack';
import type { Layer } from '@/lib/tower';

/** The part of a Rive instance the slot uses. */
export type RiveInstance = { cleanup: () => void };

/** The part of the Rive runtime the slot uses, so any `@rive-app/canvas-lite` version that has these fits. */
export type RiveRuntime = {
  Rive: new (options: { src: string; canvas: HTMLCanvasElement; autoplay: boolean; artboard?: string; stateMachines?: string | string[]; onLoadError?: () => void }) => RiveInstance;
};

/** A designer-made animation that replaces the SVG art: where the file is, how to load the runtime, which artboard and state machine to run, and what to tell the file when a chip or hat is hovered. The runtime is not a dependency of the site; the caller supplies the loader, for example `() => import('@rive-app/canvas-lite')`. */
export type RiveSource = {
  src: string;
  load: () => Promise<RiveRuntime>;
  artboard?: string;
  stateMachines?: string | string[];
  onHover?: (instance: RiveInstance, index: number | null) => void;
};

type HeroArtProps = { layers: readonly Layer[]; label: string; previewLabel: string; rive?: RiveSource };

const px = (value: number) => `calc(var(--u) * ${Math.round(value * 100) / 100})`;

function useReducedMotion(): boolean | null {
  const [reduced, setReduced] = useState<boolean | null>(null);
  useEffect(() => {
    const query = window.matchMedia('(prefers-reduced-motion: reduce)');
    const sync = () => setReduced(query.matches);
    sync();
    query.addEventListener('change', sync);
    return () => query.removeEventListener('change', sync);
  }, []);
  return reduced;
}

/** The hero art slot: the platypus wearing one flat vector hat per layer of vxc, with a chip and a leader line per hat. By default the art is the SVG stack moved by a small spring engine; `rive` swaps it for a designer-made Rive file. Without script, and under reduced motion, the stack stands in its final pose. */
export function HeroArt({ layers, label, previewLabel, rive }: HeroArtProps) {
  const signature = layers.map((layer) => `${layer.id}|${layer.top}|${layer.preview}`).join(',');
  const specs = useMemo(() => hatSpecs(layers), [signature]);
  const scene = useMemo(() => sceneOf(specs), [specs]);
  const rest = useMemo(() => stackPose(specs, { time: 0, lifts: [], animate: false }), [specs]);
  const reduced = useReducedMotion();
  const [riveFailed, setRiveFailed] = useState(false);
  const stageRef = useRef<HTMLDivElement>(null);
  const bodyRef = useRef<HTMLImageElement>(null);
  const haloRef = useRef<HTMLSpanElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const hatRefs = useRef<Array<HTMLDivElement | null>>([]);
  const hitRefs = useRef<Array<HTMLDivElement | null>>([]);
  const chipRefs = useRef<Array<HTMLLIElement | null>>([]);
  const leaderRefs = useRef<Array<HTMLElement | null>>([]);
  const dotRefs = useRef<Array<HTMLElement | null>>([]);
  const engineRef = useRef<HeroEngine | null>(null);
  const riveRef = useRef<RiveInstance | null>(null);
  const useRive = rive !== undefined && !riveFailed;
  const riveSource = rive?.src;
  const riveLoad = rive?.load;
  const artboard = rive?.artboard;
  const stateMachines = rive?.stateMachines;

  useEffect(() => {
    if (reduced === null || useRive) return;
    const all = <T,>(refs: Array<T | null>): T[] => refs.slice(0, specs.length) as T[];
    const engine = startHeroEngine(
      { stage: stageRef.current!, body: bodyRef.current!, halo: haloRef.current, hats: all(hatRefs.current), hits: all(hitRefs.current), chips: all(chipRefs.current), leaders: all(leaderRefs.current), dots: all(dotRefs.current) },
      specs,
      scene,
      !reduced,
    );
    engineRef.current = engine;
    return () => {
      engine.dispose();
      engineRef.current = null;
    };
  }, [specs, scene, reduced, useRive]);

  useEffect(() => {
    if (!useRive || !riveSource || !riveLoad) return;
    let cancelled = false;
    riveLoad()
      .then(({ Rive }) => {
        if (cancelled || !canvasRef.current) return;
        riveRef.current = new Rive({ src: riveSource, canvas: canvasRef.current, autoplay: true, artboard, stateMachines, onLoadError: () => setRiveFailed(true) });
      })
      .catch(() => {
        if (!cancelled) setRiveFailed(true);
      });
    return () => {
      cancelled = true;
      riveRef.current?.cleanup();
      riveRef.current = null;
    };
  }, [useRive, riveSource, riveLoad, artboard, stateMachines]);

  const hover = (index: number | null) => {
    engineRef.current?.hover(index);
    if (riveRef.current) rive?.onHover?.(riveRef.current, index);
  };

  const chipY = rest.hats.reduce((sum, hat) => sum + hat.seat.y, 0) / Math.max(1, rest.hats.length) - scene.top;
  const style = { '--hero-ratio': Math.round((scene.width / scene.height) * 1000) / 1000, '--u': `calc(100cqw / ${scene.width})`, '--chips-y': px(chipY) } as CSSProperties;
  return (
    <div ref={stageRef} className="hero-art" data-phase="rest" data-art={useRive ? 'rive' : 'svg'} style={style}>
      {useRive ? (
        <canvas ref={canvasRef} className="hero-rive" aria-hidden="true" />
      ) : (
        <>
          <img ref={bodyRef} className="hero-body" src={body} alt="" width={BODY.width} height={BODY.height} decoding="async" draggable={false} style={{ transform: cssTransform(rest.body, scene) }} />
          {specs.map((spec, index) =>
            spec.kind === 'top' ? (
              <span
                key={`${spec.id}-halo`}
                ref={haloRef}
                className="hero-halo"
                aria-hidden="true"
                style={{ marginTop: px(-spec.H * 0.45), width: px(spec.R * 1.9), height: px(spec.R * 1.9), transform: cssTransform(rest.hats[index]!.matrix, scene) }}
              />
            ) : null,
          )}
          {specs.map((spec, index) => {
            const box = hatBox(spec);
            return (
              <div
                key={spec.id}
                ref={(element) => {
                  hatRefs.current[index] = element;
                }}
                className="hero-hat"
                data-variant={spec.kind}
                data-hover="false"
                style={{ transform: cssTransform(rest.hats[index]!.matrix, scene) }}
              >
                <svg viewBox={`${box.x} ${box.y} ${box.width} ${box.height}`} style={{ left: px(box.x), top: px(box.y), width: px(box.width), height: px(box.height) }}>
                  {hatShapes(spec).map((shape, i) =>
                    shape.kind === 'path' ? <path key={i} className={shape.className} d={shape.d} /> : <ellipse key={i} className={shape.className} cx={shape.cx} cy={shape.cy} rx={shape.rx} ry={shape.ry} />,
                  )}
                </svg>
              </div>
            );
          })}
          {specs.map((spec, index) => {
            const box = hatBox(spec);
            const layer = layers[index]!;
            return (
              <div
                key={spec.id}
                ref={(element) => {
                  hitRefs.current[index] = element;
                }}
                className="hero-hit"
                data-off="false"
                style={{ transform: cssTransform(rest.hats[index]!.matrix, scene) }}
              >
                <Link to={layer.to} className="hero-hat-link" tabIndex={-1} aria-hidden="true" onPointerEnter={() => hover(index)} onPointerLeave={() => hover(null)}>
                  <svg viewBox={`${box.x} ${box.y} ${box.width} ${box.height}`} style={{ left: px(box.x), top: px(box.y), width: px(box.width), height: px(box.height) }}>
                    {hatSilhouette(spec).map((shape, i) =>
                      shape.kind === 'path' ? <path key={i} className="hero-hit-shape" d={shape.d} /> : <ellipse key={i} className="hero-hit-shape" cx={shape.cx} cy={shape.cy} rx={shape.rx} ry={shape.ry} />,
                    )}
                  </svg>
                </Link>
              </div>
            );
          })}
        </>
      )}
      <div className="hero-leaders" aria-hidden="true">
        {layers.map((layer, index) => (
          <span key={layer.id}>
            <i
              ref={(element) => {
                leaderRefs.current[index] = element;
              }}
              className="hero-leader"
              data-on="false"
            />
            <i
              ref={(element) => {
                dotRefs.current[index] = element;
              }}
              className="hero-dot"
              data-on="false"
            />
          </span>
        ))}
      </div>
      <ul className="hero-chips" aria-label={label}>
        {layers
          .map((layer, index) => ({ layer, index }))
          .reverse()
          .map(({ layer, index }) => (
            <li
              key={layer.id}
              ref={(element) => {
                chipRefs.current[index] = element;
              }}
              className="hero-chip"
              data-variant={specs[index]!.kind}
              data-hover="false"
              onPointerEnter={() => hover(index)}
              onPointerLeave={() => hover(null)}
              onFocus={() => hover(index)}
              onBlur={() => hover(null)}
            >
              <Link to={layer.to}>
                <span className="hero-chip-name">{layer.label}</span>
                {layer.preview ? <span className="status-badge">{previewLabel}</span> : null}
              </Link>
            </li>
          ))}
      </ul>
    </div>
  );
}
