import type { Graph } from "../../shared/types";
import { num } from "../../shared/format";

const W = 280;
const H = 170;
const PAD = 18;

/** Draws the checked function and its points on a small grid, like a sketch in an exercise book. */
export function GraphCard({ graph }: { graph: Graph }) {
  const curve = graph.curve ?? [];
  if (curve.length < 2) return <p>The graph has no points to draw.</p>;
  const ys = curve.map((p) => p[1]);
  const yMin = Math.min(0, ...ys);
  const yMax = Math.max(0, ...ys);
  const sx = (x: number) => PAD + ((x - graph.x_min) / (graph.x_max - graph.x_min)) * (W - 2 * PAD);
  const sy = (y: number) => H - PAD - ((y - yMin) / (yMax - yMin || 1)) * (H - 2 * PAD);
  const d = curve.map((p, i) => `${i ? "L" : "M"}${sx(p[0]).toFixed(1)},${sy(p[1]).toFixed(1)}`).join(" ");
  const pts = graph.points ?? [];
  return (
    <svg viewBox={`0 0 ${W} ${H}`} width="100%" role="img" aria-label={`Graph of y = ${graph.fn}`}>
      <line x1={PAD} x2={W - PAD} y1={sy(0)} y2={sy(0)} stroke="var(--ink-3)" strokeWidth="1" />
      {graph.x_min < 0 && graph.x_max > 0 && <line x1={sx(0)} x2={sx(0)} y1={PAD} y2={H - PAD} stroke="var(--ink-3)" strokeWidth="1" />}
      <path d={d} fill="none" stroke="var(--pen)" strokeWidth="2" strokeLinecap="round" />
      {pts.map(([x, y]) => (
        <g key={`${x},${y}`}>
          <circle cx={sx(x)} cy={sy(y)} r="5" fill="var(--card)" stroke="var(--pen)" strokeWidth="2" />
          <text x={sx(x)} y={sy(y) - 10} textAnchor="middle" fontSize="11" fill="var(--ink-2)">({num(x)}, {num(y)})</text>
        </g>
      ))}
      <text x={W - PAD} y={PAD - 4} textAnchor="end" fontSize="11" fill="var(--ink-2)">y = {graph.fn}</text>
    </svg>
  );
}
