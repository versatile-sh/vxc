import { type Color, Group, type Material, Mesh, MeshPhysicalMaterial, Object3D, Sprite, SpriteMaterial, type Texture } from 'three';
import { HAT3D, type Frame, type HatSpec, damp, dropHeight, introPose, sway } from '@/lib/hero3d';
import { brimGeometry, crownGeometry, ribbonGeometry } from './fedora';

/** The colours and gains of one theme, read from the design tokens. */
export type Palette = {
  felt: Color;
  feltDim: Color;
  sheen: Color;
  ribbon: Color;
  ribbonDim: Color;
  accent: Color;
  key: Color;
  rim: Color;
  shadow: Color;
  ground: Color;
  keyGain: number;
  rimGain: number;
  fillGain: number;
  envGain: number;
  glow: number;
  shadowAlpha: number;
};

export type HatRig = {
  spec: HatSpec;
  group: Group;
  oval: Group;
  face: Object3D;
  edge: Object3D;
  pickables: Mesh[];
  ribbon?: MeshPhysicalMaterial;
  glow?: Sprite;
  hover: number;
};

export type Stack = {
  lean: Group;
  yaw: Group;
  rigs: HatRig[];
  seat: number;
  felts: MeshPhysicalMaterial[];
  dispose: () => void;
};

const rad = (degrees: number) => (degrees * Math.PI) / 180;

function felt(): MeshPhysicalMaterial {
  return new MeshPhysicalMaterial({ roughness: 0.72, metalness: 0, vertexColors: true, sheen: 1, sheenRoughness: 0.5 });
}

function ribbonMaterial(): MeshPhysicalMaterial {
  return new MeshPhysicalMaterial({ roughness: 0.5, metalness: 0, sheen: 0.4, sheenRoughness: 0.6, emissiveIntensity: 0 });
}

function procedural(spec: HatSpec, covered: boolean, material: MeshPhysicalMaterial, ribbon: MeshPhysicalMaterial, oval: Group): Mesh[] {
  const crown = new Mesh(crownGeometry(spec, covered), material);
  crown.position.y = -HAT3D.brimThick / 2;
  const brim = new Mesh(brimGeometry(spec), material);
  const band = new Mesh(ribbonGeometry(spec), ribbon);
  band.position.y = -HAT3D.brimThick / 2;
  oval.add(brim, crown, band);
  return [crown, brim, band];
}

function fromModel(spec: HatSpec, template: Object3D, oval: Group, dim: boolean): Mesh[] {
  const model = template.clone(true);
  model.scale.setScalar(spec.brimR);
  const meshes: Mesh[] = [];
  model.traverse((node) => {
    if (!(node instanceof Mesh)) return;
    node.material = (node.material as Material).clone();
    if (dim && 'color' in node.material) (node.material as MeshPhysicalMaterial).color.multiplyScalar(0.7);
    meshes.push(node);
  });
  oval.scale.set(1, 1, 1);
  oval.add(model);
  return meshes;
}

/** Builds the stack: one rig per hat, each in its own group at its seat, the whole inside a leaning, turning pair of groups so that the brims show their upper side and the stack can turn on its axis. */
export function createStack(specs: readonly HatSpec[], glowMap: Texture, template?: Object3D): Stack {
  const lean = new Group();
  const yaw = new Group();
  lean.add(yaw);
  const base = felt();
  const dim = felt();
  const rigs: HatRig[] = specs.map((spec) => {
    const group = new Group();
    const oval = new Group();
    oval.scale.z = HAT3D.oval;
    group.add(oval);
    const face = new Object3D();
    face.position.set(0, spec.faceY, spec.faceZ);
    group.add(face);
    const edge = new Object3D();
    edge.position.set(spec.brimR, 0, 0);
    group.add(edge);
    const covered = spec.kind !== 'top';
    const ribbon = template ? undefined : ribbonMaterial();
    const meshes = template ? fromModel(spec, template, oval, spec.kind === 'preview') : procedural(spec, covered, spec.kind === 'preview' ? dim : base, ribbon!, oval);
    meshes.forEach((mesh) => (mesh.userData.hat = spec.index));
    const rig: HatRig = { spec, group, oval, face, edge, pickables: meshes, ribbon, hover: 0 };
    if (spec.kind === 'top') {
      const glow = new Sprite(new SpriteMaterial({ map: glowMap, transparent: true, depthWrite: false }));
      glow.position.y = spec.crownH * 0.12;
      glow.scale.set(spec.crownR * 4.2, spec.crownR * 2.2, 1);
      group.add(glow);
      rig.glow = glow;
    }
    group.visible = false;
    yaw.add(group);
    return rig;
  });
  lean.position.y = specs[0]?.y ?? 0;
  const stack: Stack = {
    lean,
    yaw,
    rigs,
    seat: specs[0]?.y ?? 0,
    felts: [base, dim],
    dispose() {
      lean.traverse((node) => {
        if (node instanceof Mesh) node.geometry.dispose();
        if (node instanceof Sprite) node.material.dispose();
      });
      rigs.forEach((rig) => rig.ribbon?.dispose());
      base.dispose();
      dim.dispose();
    },
  };
  return stack;
}

/** Applies a theme to the materials of the stack. */
export function applyPalette(stack: Stack, palette: Palette): void {
  const [base, dim] = stack.felts;
  base!.color.copy(palette.felt);
  base!.sheenColor.copy(palette.sheen);
  dim!.color.copy(palette.feltDim);
  dim!.sheenColor.copy(palette.sheen);
  for (const rig of stack.rigs) {
    const accent = rig.spec.kind === 'top';
    rig.ribbon?.color.copy(accent ? palette.accent : rig.spec.kind === 'preview' ? palette.ribbonDim : palette.ribbon);
    rig.ribbon?.emissive.copy(palette.accent);
    if (rig.glow) rig.glow.material.color.copy(palette.accent);
  }
}

export type PoseState = { time: number; intro: number; lifts: readonly number[]; hovered: number | null; frame: Frame; palette: Palette; dt: number };

/** Poses every hat for this frame: the drop-in, the idle sway, the lift under the pointer and the glow of the ribbon. */
export function poseStack(stack: Stack, state: PoseState): void {
  const { rigs, lean, yaw, seat } = stack;
  lean.rotation.x = rad(HAT3D.lean);
  const turn = sway(state.time, 0);
  yaw.rotation.y = rad(turn.yaw);
  rigs.forEach((rig, index) => {
    const { spec } = rig;
    const pose = introPose(state.intro, index);
    const motion = sway(state.time, index);
    rig.group.visible = pose.started;
    rig.group.position.set(spec.shiftX + motion.x, spec.y - seat + pose.fall * dropHeight(spec, state.frame) + pose.hop + (state.lifts[index] ?? 0), spec.shiftZ);
    rig.group.rotation.set(rad(spec.tiltX), rad(spec.yaw + motion.yaw - turn.yaw), rad(spec.tiltZ + motion.roll));
    rig.group.scale.set(1, pose.squash, 1);
    rig.hover = damp(rig.hover, state.hovered === index ? 1 : 0, 14, state.dt);
    if (rig.ribbon) {
      const top = spec.kind === 'top';
      rig.ribbon.emissiveIntensity = (top ? 0.55 : 0) + rig.hover * (top ? 0.35 : 0.4);
    }
    if (rig.glow) rig.glow.material.opacity = state.palette.glow * (0.8 + 0.2 * rig.hover) * (1 - pose.fall);
  });
}
