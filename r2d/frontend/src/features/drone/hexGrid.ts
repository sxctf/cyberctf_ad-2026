import type { Axial, HexVariant } from "./types";

export const HEX_SIZE = 36;
export const HEX_INSET = 0.92;
export const HEX_STEP_M = 10;
export const SCAN_MS = 3000;

export const BASE_HEX: Axial = { q: 10, r: 10 };

export const COL_W = Math.sqrt(3) * HEX_SIZE;
export const ROW_H = 1.5 * HEX_SIZE;

export const hexKey = (q: number, r: number): string => `${q}:${r}`;

export const GRID: Axial[] = (() => {
  const cells: Axial[] = [];
  for (let r = 1; r < 20; r++) {
    for (let q = 0; q < 20; q++) cells.push({ q, r });
  }
  return cells;
})();

export const GRID_KEYS = new Set(GRID.map((c) => hexKey(c.q, c.r)));

export const cellToPx = (q: number, r: number) => ({
  x: COL_W * (q + 0.5 * (Math.abs(r) % 2)),
  y: ROW_H * r
});

export const metersToPx = (x: number, y: number) => {
  const rf = y / HEX_STEP_M;
  const shift = 0.25 * (1 - Math.cos(Math.PI * rf));
  return {
    x: COL_W * (x / HEX_STEP_M + shift),
    y: ROW_H * rf
  };
};

export const hexPoints = (cx: number, cy: number, size: number): string => {
  const pts: string[] = [];
  for (let i = 0; i < 6; i++) {
    const a = (Math.PI / 180) * (60 * i - 30);
    pts.push(
      `${(cx + size * Math.cos(a)).toFixed(2)},${(cy + size * Math.sin(a)).toFixed(2)}`
    );
  }
  return pts.join(" ");
};

export const variantFor = (q: number, r: number): HexVariant => {
  const pool: HexVariant[] = ["olive", "moss", "slate", "rust"];
  let h = (q * 73856093) ^ (r * 19349663);
  h = (h ^ (h >> 13)) >>> 0;
  return pool[h % pool.length];
};

export const WORLD_BOUNDS = (() => {
  const pad = HEX_SIZE * 1.2;
  const xs = GRID.map((c) => cellToPx(c.q, c.r).x);
  const ys = GRID.map((c) => cellToPx(c.q, c.r).y);
  const minX = Math.min(...xs) - pad;
  const maxX = Math.max(...xs) + pad;
  const minY = Math.min(...ys) - pad;
  const maxY = Math.max(...ys) + pad;
  return { minX, minY, w: maxX - minX, h: maxY - minY };
})();
