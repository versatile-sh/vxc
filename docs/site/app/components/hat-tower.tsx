import type { CSSProperties } from 'react';
import { Link } from 'react-router';
import { POSE_FRONT, POSE_FRONT_BOX } from '@/lib/pose';
import { HAT, placeLayer, towerBox, type Layer, type PlacedLayer } from '@/lib/tower';

const variantOf = (layer: Layer) => (layer.top ? 'top' : layer.preview ? 'preview' : 'base');

function Hat({ layer, previewLabel }: { layer: PlacedLayer; previewLabel: string }) {
  const { brimRx, crownRx, crownH } = layer;
  const crownRy = crownRx * HAT.crownRyShare;
  const brimRy = HAT.brimRy;
  const hit = { x: -brimRx, y: -crownH - crownRy, width: 2 * brimRx, height: crownH + crownRy + brimRy + HAT.edge };
  return (
    <g transform={`translate(${POSE_FRONT_BOX.centre + layer.shift} ${layer.y}) rotate(${layer.tilt})`}>
      <Link to={layer.to} className="hat-link" aria-label={layer.preview ? `${layer.label}, ${previewLabel}` : layer.label}>
        <rect className="hat-hit" {...hit} />
        <g className="tower-hat" data-variant={variantOf(layer)} style={{ '--i': layer.index } as CSSProperties}>
          <g className="hat-lift">
            <path className="hat-edge" d={`M${-brimRx} 0V${HAT.edge}A${brimRx} ${brimRy} 0 0 0 ${brimRx} ${HAT.edge}V0Z`} />
            <ellipse className="hat-brim" rx={brimRx} ry={brimRy} />
            <path className="hat-crown" d={`M${-crownRx} ${-crownH}V0A${crownRx} ${crownRy} 0 0 0 ${crownRx} 0V${-crownH}Z`} />
            <ellipse className="hat-top" cy={-crownH} rx={crownRx} ry={crownRy} />
            <path className="hat-band" d={`M${-crownRx} ${-crownH + 14}A${crownRx} ${crownRy} 0 0 0 ${crownRx} ${-crownH + 14}`} />
            <text className="hat-label" y={HAT.labelY} textAnchor="middle">
              {layer.label}
            </text>
            {layer.preview ? (
              <g className="hat-tag" transform={`translate(${brimRx + 4} ${-4})`}>
                <rect width={previewLabel.length * 10 + 20} height="26" rx="13" />
                <text x={(previewLabel.length * 10 + 20) / 2} y="18" textAnchor="middle">
                  {previewLabel}
                </text>
              </g>
            ) : null}
          </g>
        </g>
      </Link>
    </g>
  );
}

/** The platypus wearing one hat per layer of vxc, the foundation at the bottom and the tools on top, each hat a link to its page; the box is fixed, so the hats dropping in move nothing. */
export function HatTower({ layers, label, previewLabel, className }: { layers: readonly Layer[]; label: string; previewLabel: string; className?: string }) {
  const placed = layers.map((layer, index) => placeLayer(layer, index));
  const box = towerBox(placed);
  const top = placed[placed.length - 1];
  return (
    <svg
      className={className ? `tower ${className}` : 'tower'}
      viewBox={`${box.x} ${box.y} ${box.width} ${box.height}`}
      role="group"
      aria-label={label}
      style={{ '--tower-ratio': `${box.width} / ${box.height}` } as CSSProperties}
    >
      <defs>
        <linearGradient id="tower-body" gradientUnits="userSpaceOnUse" x1="532" y1="398" x2="532" y2="792">
          <stop offset="0" className="stop-body-hi" />
          <stop offset="1" className="stop-body-lo" />
        </linearGradient>
        <linearGradient id="tower-hat-base" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" className="stop-hat-lit" />
          <stop offset="1" className="stop-hat-shade" />
        </linearGradient>
        <linearGradient id="tower-hat-preview" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" className="stop-dim-lit" />
          <stop offset="1" className="stop-dim-shade" />
        </linearGradient>
        <linearGradient id="tower-hat-top" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" className="stop-top-lit" />
          <stop offset="1" className="stop-top-shade" />
        </linearGradient>
        <radialGradient id="tower-shade">
          <stop offset="0" className="stop-shade" />
          <stop offset="1" className="stop-shade-end" />
        </radialGradient>
        <radialGradient id="tower-pool">
          <stop offset="0" className="stop-pool" />
          <stop offset="1" className="stop-pool-end" />
        </radialGradient>
      </defs>
      {top ? <ellipse className="tower-pool" cx={POSE_FRONT_BOX.centre} cy={top.y + 40} rx="210" ry="170" fill="url(#tower-pool)" /> : null}
      <g className="tower-figure" aria-hidden="true">
        {POSE_FRONT.map((part, index) => (
          <path key={index} className={`vx-${part.role}`} d={part.d} />
        ))}
      </g>
      {placed[0] ? <ellipse className="tower-shade" cx={POSE_FRONT_BOX.centre} cy={placed[0].y + HAT.edge + 14} rx={placed[0].brimRx * 0.8} ry="20" fill="url(#tower-shade)" /> : null}
      {placed.map((layer) => (
        <Hat key={layer.id} layer={layer} previewLabel={previewLabel} />
      ))}
    </svg>
  );
}
