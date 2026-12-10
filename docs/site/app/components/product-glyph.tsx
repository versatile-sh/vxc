import type { ReactNode } from 'react';
import { Link } from '@/components/site-link';
import { AlignLeft, FlaskConical, Layers, ScanSearch, Workflow, Zap, type LucideIcon } from 'lucide-react';

const glyphs = {
  vxlint: ScanSearch,
  vxfmt: AlignLeft,
  vxtest: FlaskConical,
  vtc: Workflow,
  shinsoku: Zap,
  versatile: Layers,
} satisfies Record<string, LucideIcon>;

export type ProductId = keyof typeof glyphs;

/** Whether the id names a Versatile product that has a glyph. */
export function isProduct(id: string): id is ProductId {
  return Object.hasOwn(glyphs, id);
}

/** The glyph of one Versatile product: one stroke set for the whole site, in the colour of its text. */
export function ProductGlyph({ id, className }: { id: ProductId; className?: string }) {
  const Icon = glyphs[id];
  return <Icon aria-hidden="true" className={className ? `glyph ${className}` : 'glyph'} />;
}

/** A product named inside a sentence: its glyph, then its name in bold; a link when it has a destination, and never split across lines. */
export function InlineProduct({ id, to, href, children }: { id: ProductId; to?: string; href?: string; children: ReactNode }) {
  const inner = (
    <>
      <ProductGlyph id={id} />
      <b>{children}</b>
    </>
  );
  if (to)
    return (
      <Link className="inline-product" to={to}>
        {inner}
      </Link>
    );
  if (href)
    return (
      <a className="inline-product" href={href} target="_blank" rel="noopener noreferrer">
        {inner}
      </a>
    );
  return <span className="inline-product">{inner}</span>;
}
