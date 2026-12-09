import { AnimationClip, Box3, Group, type Object3D, SkinnedMesh, Vector3 } from 'three';
import type { GLTF } from 'three/addons/loaders/GLTFLoader.js';
import { BODY_WORLD, HAT3D, type HatShape } from '@/lib/hero3d';

/** A body model: the GLB with the rig, the GLBs that carry its idle and wave clips, and the turn in degrees that makes it face the camera. */
export type BodyModel = { url: string; idle?: string; wave?: string; yaw?: number };

/** Loads a GLB, meshopt-compressed ones included; the loader and the decoder are fetched only when a model is asked for. */
export async function loadGltf(url: string): Promise<GLTF> {
  const [{ GLTFLoader }, { MeshoptDecoder }] = await Promise.all([import('three/addons/loaders/GLTFLoader.js'), import('three/addons/libs/meshopt_decoder.module.js')]);
  const loader = new GLTFLoader();
  loader.setMeshoptDecoder(MeshoptDecoder);
  return loader.loadAsync(url);
}

/** Turns a body model to face the camera, scales it to the height of the body art, stands its feet on the floor and puts its head on the hat axis. */
export function fitBody(gltf: GLTF, yaw = 0): Object3D {
  const root = gltf.scene;
  root.rotation.y = (yaw * Math.PI) / 180;
  root.updateMatrixWorld(true);
  const size = new Box3().setFromObject(root).getSize(new Vector3());
  root.scale.multiplyScalar(BODY_WORLD.height / size.y);
  root.updateMatrixWorld(true);
  const box = new Box3().setFromObject(root);
  const head = root.getObjectByName('Head')?.getWorldPosition(new Vector3()) ?? box.getCenter(new Vector3());
  root.position.sub(new Vector3(head.x, box.min.y, head.z));
  root.traverse((node) => {
    if (node instanceof SkinnedMesh) node.frustumCulled = false;
  });
  return root;
}

/** Scales a hat model to a brim of radius one, never taller than the stack allows, centred on the axis with its brim underside at the base, and reports its proportions. */
export function fitHat(gltf: GLTF): { template: Object3D; shape: HatShape } {
  const model = gltf.scene;
  const size = new Box3().setFromObject(model).getSize(new Vector3());
  model.scale.multiplyScalar(2 / size.x);
  model.scale.y *= Math.min(1, HAT3D.modelHeight / ((size.y * 2) / size.x));
  model.updateMatrixWorld(true);
  const box = new Box3().setFromObject(model);
  const centre = box.getCenter(new Vector3());
  model.position.sub(new Vector3(centre.x, box.min.y + HAT3D.brimThick / 2, centre.z));
  const template = new Group();
  template.add(model);
  const height = box.max.y - box.min.y;
  return { template, shape: { crownShare: HAT3D.crownShare, crownHShare: height, topCrownHShare: height } };
}

/** Picks the clip to loop: the one named idle among the clips of the body file and of the idle file, or the first of them. */
export function idleClip(clips: readonly AnimationClip[]): AnimationClip | undefined {
  return AnimationClip.findByName([...clips], 'idle') ?? clips.find((clip) => /idle/i.test(clip.name)) ?? clips[0];
}
