export type ControlSize = 'xs' | 'sm' | 'md' | 'lg';

type ButtonOptions = { variant?: 'primary' | 'accent' | 'secondary' | 'dashed' | 'quiet'; size?: ControlSize };

type BadgeTone = 'neutral' | 'planned' | 'available' | 'outline';

/** Class string of the one button language, for links and real buttons alike: a small speech bubble with its tail. */
export function button({ variant = 'primary', size = 'md' }: ButtonOptions = {}): string {
  return `btn btn-${variant} btn-${size} bubble-word`;
}

/** Class string of a button that is only an icon: round, quiet until pointed at. Everything with words is a `button()`. */
export function iconButton({ size = 'sm' }: { size?: ControlSize } = {}): string {
  return `icon-btn btn-${size} round`;
}

/** Class string of a badge: a few words in a small bubble, never clickable. */
export function badge(tone: BadgeTone = 'neutral'): string {
  return `badge badge-${tone} bubble-word`;
}
