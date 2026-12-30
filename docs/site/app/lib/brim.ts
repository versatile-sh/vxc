/** Two distances: in the pixels of a picture, or on the screen. */
export type Point = readonly [x: number, y: number];

/** How far the brim goes past each tip the picture draws, with the drawn brim as the unit. */
export type Reach = { left: number; right: number };

/** The hat in a picture of the platypus: the size of the picture, the middle and the length of the brim, the degrees it leans, its thickness next to the strip of clay, and the lower edge of its band. */
export type Pose = { width: number; height: number; middle: Point; length: number; lean: number; thick: number; band: readonly Point[] };

/** Both pictures, in their own pixels; a band is measured from the middle of its brim with the hat held level. */
export const poses = {
  rides: {
    width: 646,
    height: 880,
    middle: [402, 172.6],
    length: 447,
    lean: 10.7,
    thick: 0.82,
    band: [[161, -38], [157, -28], [141, -27], [93, -26], [45, -27], [-3, -29], [-39, -31], [-75, -32], [-123, -31], [-147, -29], [-152, -38]],
  },
  waits: {
    width: 719,
    height: 760,
    middle: [400, 183.5],
    length: 456,
    lean: 13.7,
    thick: 1,
    band: [[163, -40], [158, -32], [145, -26], [121, -20], [97, -16], [61, -14], [25, -13], [-11, -14], [-47, -16], [-83, -18], [-119, -20], [-143, -22], [-155, -24], [-161, -30], [-163, -40]],
  },
} as const satisfies Record<string, Pose>;

/** How long the brim of the strip of clay is in the pixels of its picture: as long as the one it covers. */
export const STRIP = 456;

const CROWN: readonly Point[] = [[-170, -38], [-167, -50], [-156, -64], [-143, -103], [-128, -130], [-110, -149], [-78, -165], [-30, -172], [50, -177], [96, -177], [114, -164], [128, -146], [138, -127], [147, -95], [152, -72], [160, -65], [167, -48], [169, -38]];
const ABOVE_TEETH = -75;
const WIDER = 1.3;
const NEARLY = 0.95;

/** Each return rolls the brim out to 1.3 times its width, never past the edges of the window; one that would stop just short of them meets them. */
export const widened = (wide: number, room: Reach) => {
  const most = 1 + room.left + room.right;
  return wide * WIDER > most * NEARLY ? most : wide * WIDER;
};

/** Both sides grow alike until one meets its edge of the window; the other takes what is left. */
export const reachOf = (wide: number, room: Reach): Reach => {
  const more = wide - 1;
  const left = Math.min(room.left, Math.max(more / 2, more - room.right));
  return { left, right: Math.min(room.right, more - left) };
};

/** Whether both tips are at the edges of the window. */
export const meetsEdges = (wide: number, room: Reach) => wide >= 1 + room.left + room.right;

const leant = ({ lean }: Pose, [x, y]: Point): Point => {
  const angle = (lean * Math.PI) / 180;
  return [x * Math.cos(angle) + y * Math.sin(angle), y * Math.cos(angle) - x * Math.sin(angle)];
};

/** The part of a picture that lies over the brim, the crown with its band, as a clip path. */
export const crownPath = (pose: Pose) =>
  `polygon(${[...CROWN, ...pose.band]
    .map((point) => leant(pose, point))
    .map(([x, y]) => `${(((pose.middle[0] + x) / pose.width) * 100).toFixed(2)}% ${(((pose.middle[1] + y) / pose.height) * 100).toFixed(2)}%`)
    .join(', ')})`;

type Box = { left: number; width: number; bottom: number };

/** How many drawn brims fit between each tip of the hat and that edge of the page, measured along the brim. */
export const roomOf = (pose: Pose, box: Box, page: { left: number; right: number }): Reach => {
  const unit = box.width / pose.width;
  const x = box.left + pose.middle[0] * unit;
  const brim = leant(pose, [pose.length, 0])[0] * unit;
  return { left: Math.max(0, (x - page.left) / brim - 0.5), right: Math.max(0, (page.right - x) / brim - 0.5) };
};

/** The line a saw as wide as the window cuts, from its left edge to its right one. It goes around the crown, so the hat stays on his head. */
export const cutLine = (pose: Pose, box: Box, width: number): Point[] => {
  const unit = box.width / pose.width;
  const onScreen = (point: Point): Point => {
    const [x, y] = leant(pose, point);
    return [box.left + (pose.middle[0] + x) * unit, box.bottom - (pose.height - pose.middle[1] - y) * unit];
  };
  const crown = CROWN.filter(([, y]) => y <= ABOVE_TEETH);
  const [from, to] = [onScreen([crown[0]![0] - 4, ABOVE_TEETH]), onScreen([crown.at(-1)![0] + 5, ABOVE_TEETH])];
  const climb = (to[1] - from[1]) / (to[0] - from[0]);
  return [[0, from[1] - from[0] * climb], from, ...crown.map(onScreen), to, [width, to[1] + (width - to[0]) * climb]];
};
