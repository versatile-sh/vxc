import {
  type AnimationAction,
  AnimationMixer,
  CanvasTexture,
  Color,
  DirectionalLight,
  HemisphereLight,
  LinearMipmapLinearFilter,
  LoopOnce,
  Mesh,
  MeshBasicMaterial,
  NeutralToneMapping,
  type Object3D,
  PerspectiveCamera,
  PlaneGeometry,
  PMREMGenerator,
  Raycaster,
  SRGBColorSpace,
  Scene,
  type Texture,
  TextureLoader,
  Vector2,
  Vector3,
  WebGLRenderer,
} from 'three';
import { RoomEnvironment } from 'three/addons/environments/RoomEnvironment.js';
import { BODY_WORLD, FEDORA_SHAPE, FOV, HAT3D, type HatShape, cameraDistance, damp, frameOf, hatSpecs, liftTarget } from '@/lib/hero3d';
import type { Layer } from '@/lib/tower';
import { type BodyModel, fitBody, fitHat, idleClip, loadGltf } from './models';
import { type Palette, applyPalette, createStack, poseStack } from './stack';

/** What the scene needs from the page: the boxes it draws in and listens on, one list item per hat, the body art for each theme and, optionally, models. */
export type HatSceneOptions = {
  stage: HTMLElement;
  host: HTMLElement;
  items: readonly HTMLElement[];
  layers: readonly Layer[];
  body: { light: string; dark: string };
  bodyModel?: BodyModel;
  hatModel?: string;
  onFail: () => void;
};

export type HatScene = { hover: (index: number | null) => void; dispose: () => void };

const BACKDROP = 2.6;
const MAX_PIXEL_RATIO = 2;
const SLOW_FRAME = 0.026;

function readPalette(element: Element): Palette {
  const css = getComputedStyle(element);
  const color = (name: string) => new Color(css.getPropertyValue(name).trim());
  const number = (name: string) => Number.parseFloat(css.getPropertyValue(name));
  return {
    felt: color('--fedora-felt'),
    feltDim: color('--fedora-felt-dim'),
    sheen: color('--fedora-sheen'),
    ribbon: color('--fedora-ribbon'),
    ribbonDim: color('--fedora-ribbon-dim'),
    accent: color('--fedora-accent'),
    key: color('--fedora-key'),
    rim: color('--fedora-rim'),
    shadow: color('--fedora-shadow'),
    ground: color('--fedora-ground'),
    keyGain: number('--fedora-key-gain'),
    rimGain: number('--fedora-rim-gain'),
    fillGain: number('--fedora-fill-gain'),
    envGain: number('--fedora-env-gain'),
    glow: number('--fedora-glow'),
    shadowAlpha: number('--fedora-shadow-alpha'),
  };
}

function softDisc(): CanvasTexture {
  const canvas = document.createElement('canvas');
  canvas.width = 128;
  canvas.height = 128;
  const context = canvas.getContext('2d')!;
  const gradient = context.createRadialGradient(64, 64, 0, 64, 64, 64);
  gradient.addColorStop(0, 'rgba(255,255,255,1)');
  gradient.addColorStop(0.45, 'rgba(255,255,255,0.45)');
  gradient.addColorStop(1, 'rgba(255,255,255,0)');
  context.fillStyle = gradient;
  context.fillRect(0, 0, 128, 128);
  return new CanvasTexture(canvas);
}

const isDark = () => document.documentElement.classList.contains('dark');

/** Draws the hat stack into `host`: loads what it needs, compiles the shaders, renders a first frame and returns the handle; the caller shows the canvas then. It rejects, with everything released, when anything fails. */
export async function createHatScene(options: HatSceneOptions): Promise<HatScene> {
  const { stage, host, items, layers } = options;
  const disposers: Array<() => void> = [];
  const dispose = () => {
    for (const release of disposers.splice(0).reverse()) release();
  };
  const build = async (): Promise<HatScene> => {
    const renderer = new WebGLRenderer({ antialias: true, alpha: true, powerPreference: 'high-performance' });
    renderer.setClearColor(0x000000, 0);
    renderer.toneMapping = NeutralToneMapping;
    renderer.domElement.setAttribute('aria-hidden', 'true');
    renderer.domElement.className = 'tower-canvas';
    host.append(renderer.domElement);
    disposers.push(() => {
      renderer.setAnimationLoop(null);
      renderer.domElement.remove();
      renderer.dispose();
      renderer.forceContextLoss();
    });
    const onContextLost = (event: Event) => {
      event.preventDefault();
      options.onFail();
    };
    renderer.domElement.addEventListener('webglcontextlost', onContextLost);
    disposers.push(() => renderer.domElement.removeEventListener('webglcontextlost', onContextLost));

    const scene = new Scene();
    const environment = new PMREMGenerator(renderer);
    const room = new RoomEnvironment();
    const environmentTarget = environment.fromScene(room, 0.04);
    scene.environment = environmentTarget.texture;
    disposers.push(() => {
      environmentTarget.dispose();
      environment.dispose();
      room.dispose();
    });

    const hemisphere = new HemisphereLight();
    const key = new DirectionalLight();
    key.position.set(-3.5, 6, 5);
    const rim = new DirectionalLight();
    rim.position.set(4, 3, -5);
    scene.add(hemisphere, key, rim);

    const hatGltf = options.hatModel ? await loadGltf(options.hatModel).catch(() => null) : null;
    const fitted = hatGltf ? fitHat(hatGltf) : null;
    const shape: HatShape = fitted?.shape ?? FEDORA_SHAPE;
    const specs = hatSpecs(layers, shape);
    const frame = frameOf(specs);
    const distance = cameraDistance(frame);
    const camera = new PerspectiveCamera(FOV, 1, 1, distance * 4);
    camera.position.set(0, frame.centre, distance);
    camera.lookAt(0, frame.centre, 0);
    camera.updateMatrixWorld();

    const disc = softDisc();
    const stack = createStack(specs, disc, fitted?.template);
    scene.add(stack.lean);
    disposers.push(() => {
      stack.dispose();
      disc.dispose();
    });

    const backdropScale = (distance + BACKDROP) / distance;
    const backdrop = (plane: Mesh, x: number, y: number, width: number, height: number) => {
      plane.position.set(x * backdropScale, frame.centre + (y - frame.centre) * backdropScale, -BACKDROP);
      plane.scale.set(width * backdropScale, height * backdropScale, 1);
    };
    const unit = new PlaneGeometry(1, 1);
    disposers.push(() => unit.dispose());

    const shadow = new Mesh(unit, new MeshBasicMaterial({ map: disc, transparent: true, depthWrite: false, toneMapped: false }));
    shadow.renderOrder = 2;
    backdrop(shadow, 0, specs[0]!.y - 0.34, HAT3D.brimR * 2.1, 1);
    scene.add(shadow);
    disposers.push(() => (shadow.material as MeshBasicMaterial).dispose());

    const anisotropy = Math.min(8, renderer.capabilities.getMaxAnisotropy());
    const loader = new TextureLoader();
    const textures = new Map<string, Texture>();
    const bodyTexture = async (url: string) => {
      const cached = textures.get(url);
      if (cached) return cached;
      const texture = await loader.loadAsync(url);
      texture.colorSpace = SRGBColorSpace;
      texture.anisotropy = anisotropy;
      texture.minFilter = LinearMipmapLinearFilter;
      textures.set(url, texture);
      return texture;
    };
    disposers.push(() => textures.forEach((texture) => texture.dispose()));

    let mixer: AnimationMixer | null = null;
    let wave: (() => Promise<void>) | null = null;
    let billboard: Mesh | null = null;
    const bodyGltf = options.bodyModel ? await loadGltf(options.bodyModel.url).catch(() => null) : null;
    if (bodyGltf && options.bodyModel) {
      const root: Object3D = fitBody(bodyGltf, options.bodyModel.yaw);
      scene.add(root);
      disposers.push(() => scene.remove(root));
      const idleFile = options.bodyModel.idle ? await loadGltf(options.bodyModel.idle).catch(() => null) : null;
      const idle = idleClip([...bodyGltf.animations, ...(idleFile?.animations ?? [])]);
      const player = new AnimationMixer(root);
      mixer = player;
      const idleAction = idle ? player.clipAction(idle) : null;
      idleAction?.play();
      const waveUrl = options.bodyModel.wave;
      let waveAction: AnimationAction | null = null;
      if (waveUrl && idleAction) {
        wave = async () => {
          if (!waveAction) {
            const clip = (await loadGltf(waveUrl).catch(() => null))?.animations[0];
            if (!clip) {
              wave = null;
              return;
            }
            waveAction = player.clipAction(clip);
            waveAction.setLoop(LoopOnce, 1);
          }
          const playing = waveAction;
          playing.reset().play();
          idleAction.crossFadeTo(playing, 0.25, false);
          const done = () => {
            player.removeEventListener('finished', done);
            idleAction.reset().play();
            playing.crossFadeTo(idleAction, 0.25, false);
          };
          player.addEventListener('finished', done);
        };
      }
      disposers.push(() => mixer?.stopAllAction());
    } else {
      const url = isDark() ? options.body.dark : options.body.light;
      const map = await bodyTexture(url);
      billboard = new Mesh(unit, new MeshBasicMaterial({ map, transparent: true, depthWrite: false, toneMapped: false }));
      billboard.renderOrder = 1;
      backdrop(billboard, BODY_WORLD.headOffset, BODY_WORLD.height / 2, BODY_WORLD.width, BODY_WORLD.height);
      scene.add(billboard);
      disposers.push(() => (billboard!.material as MeshBasicMaterial).dispose());
    }

    let palette = readPalette(stage);
    const tint = () => {
      palette = readPalette(stage);
      applyPalette(stack, palette);
      key.color.copy(palette.key);
      key.intensity = palette.keyGain;
      rim.color.copy(palette.rim);
      rim.intensity = palette.rimGain;
      hemisphere.color.copy(palette.key);
      hemisphere.groundColor.copy(palette.ground);
      hemisphere.intensity = palette.fillGain;
      scene.environmentIntensity = palette.envGain;
      const shadowMaterial = shadow.material as MeshBasicMaterial;
      shadowMaterial.color.copy(palette.shadow);
      shadowMaterial.opacity = palette.shadowAlpha;
      if (billboard) {
        const material = billboard.material as MeshBasicMaterial;
        void bodyTexture(isDark() ? options.body.dark : options.body.light).then((map) => {
          material.map = map;
          material.needsUpdate = true;
        });
      }
    };
    tint();
    const themeWatch = new MutationObserver(tint);
    themeWatch.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
    disposers.push(() => themeWatch.disconnect());

    let width = 1;
    let height = 1;
    let pixelRatio = Math.min(window.devicePixelRatio || 1, MAX_PIXEL_RATIO);
    const resize = () => {
      width = Math.max(1, host.clientWidth);
      height = Math.max(1, host.clientHeight);
      renderer.setPixelRatio(pixelRatio);
      renderer.setSize(width, height, false);
      camera.aspect = width / height;
      camera.updateProjectionMatrix();
    };
    resize();
    const sizeWatch = new ResizeObserver(resize);
    sizeWatch.observe(host);
    disposers.push(() => sizeWatch.disconnect());

    const faces = items.map((item) => item.querySelector<HTMLElement>('.tower-face'));
    const edges = items.map((item) => item.querySelector<HTMLElement>('.tower-edge'));
    const shown = items.map(() => false);
    const placed = items.map(() => ({ face: '', edge: '' }));
    const anchor = new Vector3();
    const project = (target: Object3D, element: HTMLElement | null, slot: 'face' | 'edge', index: number) => {
      if (!element) return;
      target.getWorldPosition(anchor).project(camera);
      const value = `translate3d(${((anchor.x * 0.5 + 0.5) * width).toFixed(1)}px, ${((-anchor.y * 0.5 + 0.5) * height).toFixed(1)}px, 0)`;
      if (placed[index]![slot] === value) return;
      placed[index]![slot] = value;
      element.style.transform = value;
    };

    const lifts = specs.map(() => 0);
    let pointerHover: number | null = null;
    let domHover: number | null = null;
    let shownHover: number | null = null;
    let pointer: { x: number; y: number } | null = null;
    const raycaster = new Raycaster();
    const ndc = new Vector2();
    const pick = (clientX: number, clientY: number): number | null => {
      const rect = host.getBoundingClientRect();
      ndc.set(((clientX - rect.left) / rect.width) * 2 - 1, -(((clientY - rect.top) / rect.height) * 2 - 1));
      raycaster.setFromCamera(ndc, camera);
      const targets = stack.rigs.filter((rig) => rig.group.visible).flatMap((rig) => rig.pickables);
      const hit = raycaster.intersectObjects(targets, false)[0];
      return hit ? (hit.object.userData.hat as number) : null;
    };
    const onMove = (event: PointerEvent) => {
      pointer = { x: event.clientX, y: event.clientY };
    };
    const onLeave = () => {
      pointer = null;
      pointerHover = null;
      stage.style.cursor = '';
    };
    const onClick = (event: MouseEvent) => {
      if ((event.target as Element).closest('a')) return;
      const index = pick(event.clientX, event.clientY);
      if (index === null) {
        void wave?.();
        return;
      }
      items[index]?.querySelector<HTMLAnchorElement>('a')?.click();
    };
    stage.addEventListener('pointermove', onMove);
    stage.addEventListener('pointerleave', onLeave);
    stage.addEventListener('click', onClick);
    disposers.push(() => {
      stage.removeEventListener('pointermove', onMove);
      stage.removeEventListener('pointerleave', onLeave);
      stage.removeEventListener('click', onClick);
      stage.style.cursor = '';
    });

    let time = 0;
    let intro = 0;
    let last = 0;
    let slow = 0;
    let frames = 0;
    const frameOnce = (now: number) => {
      const raw = last ? (now - last) / 1000 : 1 / 60;
      last = now;
      const dt = Math.min(0.1, raw);
      time += dt;
      intro += dt;
      if (pointer) {
        pointerHover = pick(pointer.x, pointer.y);
        stage.style.cursor = pointerHover === null ? '' : 'pointer';
      }
      const hovered = pointerHover ?? domHover;
      specs.forEach((_, index) => {
        lifts[index] = damp(lifts[index]!, liftTarget(index, hovered), 12, dt);
      });
      poseStack(stack, { time, intro, lifts, hovered, frame, palette, dt });
      mixer?.update(dt);
      stack.lean.updateMatrixWorld(true);
      stack.rigs.forEach((rig, index) => {
        const visible = rig.group.visible;
        if (shown[index] !== visible) {
          shown[index] = visible;
          items[index]!.dataset.state = visible ? 'in' : 'out';
        }
        project(rig.face, faces[index] ?? null, 'face', index);
        project(rig.edge, edges[index] ?? null, 'edge', index);
      });
      if (hovered !== shownHover) {
        shownHover = hovered;
        items.forEach((item, index) => {
          item.dataset.hover = String(index === hovered);
        });
      }
      renderer.render(scene, camera);
      slow += raw > SLOW_FRAME ? 1 : 0;
      frames += 1;
      if (frames === 45) {
        if (slow > 30 && pixelRatio > 1) {
          pixelRatio = Math.max(1, pixelRatio - 0.5);
          resize();
        }
        slow = 0;
        frames = 0;
      }
    };

    const guarded = (now: number) => {
      try {
        frameOnce(now);
      } catch {
        renderer.setAnimationLoop(null);
        options.onFail();
      }
    };
    let onScreen = true;
    const sync = () => {
      const running = onScreen && !document.hidden;
      if (!running) last = 0;
      renderer.setAnimationLoop(running ? guarded : null);
    };
    const view = new IntersectionObserver((entries) => {
      onScreen = entries[entries.length - 1]?.isIntersecting ?? true;
      sync();
    });
    view.observe(stage);
    document.addEventListener('visibilitychange', sync);
    disposers.push(() => {
      view.disconnect();
      document.removeEventListener('visibilitychange', sync);
    });

    stack.rigs.forEach((rig) => (rig.group.visible = true));
    await renderer.compileAsync(scene, camera);
    stack.rigs.forEach((rig) => (rig.group.visible = false));
    frameOnce(performance.now());
    sync();

    return {
      hover(index) {
        domHover = index;
      },
      dispose,
    };
  };
  try {
    return await build();
  } catch (error) {
    dispose();
    throw error;
  }
}
