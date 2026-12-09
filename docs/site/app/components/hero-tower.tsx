import { type CSSProperties, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router';
import bodyDark from '@/assets/mascot/vx-platypus-body-dark.webp';
import bodyLight from '@/assets/mascot/vx-platypus-body.webp';
import { HatTower } from '@/components/hat-tower';
import type { BodyModel } from '@/hero-3d/models';
import type { HatScene } from '@/hero-3d/scene';
import { readHero3dEnv, wants3d } from '@/lib/hero3d';
import { type Layer, placeLayer, towerBox } from '@/lib/tower';

type HeroTowerProps = {
  layers: readonly Layer[];
  label: string;
  previewLabel: string;
  bodyModel?: BodyModel;
  hatModel?: string;
};

function whenIdle(run: () => void): () => void {
  if (typeof window.requestIdleCallback === 'function') {
    const id = window.requestIdleCallback(run, { timeout: 1500 });
    return () => window.cancelIdleCallback(id);
  }
  const id = window.setTimeout(run, 400);
  return () => window.clearTimeout(id);
}

const variantOf = (layer: Layer) => (layer.top ? 'top' : layer.preview ? 'preview' : 'base');

/** The hero stack: the SVG stack in the fixed box until the device is known to afford the 3D scene, then, after first paint, the scene is downloaded and the labels, real links, ride on its hats; `bodyModel` and `hatModel` swap the art for GLB models. */
export function HeroTower(props: HeroTowerProps) {
  const { layers, label, previewLabel } = props;
  const [enabled, setEnabled] = useState(false);
  const [ready, setReady] = useState(false);
  const stageRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const sceneRef = useRef<HatScene | null>(null);
  const latest = useRef(props);

  useEffect(() => {
    latest.current = props;
  });

  useEffect(() => {
    if (!wants3d(readHero3dEnv())) return;
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const stop = () => {
      if (motion.matches) setEnabled(false);
    };
    motion.addEventListener('change', stop);
    const cancel = whenIdle(() => setEnabled(true));
    return () => {
      motion.removeEventListener('change', stop);
      cancel();
    };
  }, []);

  useEffect(() => {
    if (!enabled) return;
    let cancelled = false;
    let scene: HatScene | null = null;
    const { layers: current, bodyModel, hatModel } = latest.current;
    import('@/hero-3d/scene')
      .then(({ createHatScene }) =>
        createHatScene({
          stage: stageRef.current!,
          host: hostRef.current!,
          items: Array.from(listRef.current!.children) as HTMLElement[],
          layers: current,
          body: { light: bodyLight, dark: bodyDark },
          bodyModel,
          hatModel,
          onFail: () => setEnabled(false),
        }),
      )
      .then((created) => {
        if (cancelled) {
          created.dispose();
          return;
        }
        scene = created;
        sceneRef.current = created;
        setReady(true);
      })
      .catch(() => {
        if (!cancelled) setEnabled(false);
      });
    return () => {
      cancelled = true;
      sceneRef.current = null;
      scene?.dispose();
      setReady(false);
    };
  }, [enabled]);

  const box = towerBox(layers.map((layer, index) => placeLayer(layer, index)));
  const mode = !enabled ? 'static' : ready ? 'live' : 'loading';
  return (
    <div ref={stageRef} className="tower-stage" data-mode={mode} style={{ '--tower-ratio': `${box.width} / ${box.height}` } as CSSProperties}>
      <div className="tower-fallback" inert={mode === 'live'}>
        <HatTower layers={layers} label={label} previewLabel={previewLabel} />
      </div>
      {enabled ? (
        <div ref={hostRef} className="tower-3d">
          <ul ref={listRef} className="tower-labels" aria-label={label}>
            {layers.map((layer, index) => (
              <li
                key={layer.id}
                className="tower-item"
                data-variant={variantOf(layer)}
                onPointerEnter={() => sceneRef.current?.hover(index)}
                onPointerLeave={() => sceneRef.current?.hover(null)}
                onFocus={() => sceneRef.current?.hover(index)}
                onBlur={() => sceneRef.current?.hover(null)}
              >
                <Link className="tower-face" to={layer.to} aria-label={layer.preview ? `${layer.label}, ${previewLabel}` : undefined}>
                  {layer.label}
                </Link>
                {layer.preview ? (
                  <span className="tower-edge" aria-hidden="true">
                    {previewLabel}
                  </span>
                ) : null}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </div>
  );
}
