import { HEX_STEP_M } from "./hexGrid";
import type { DroneFrame } from "./types";

export interface Sample {
  x: number;
  y: number;
  q: number;
  r: number;
  t: number;
}

interface Track {
  id: number;
  samples: Sample[];
  f: number;
  rate: number;
  lastQ: number;
  lastR: number;
}

export type RenderCb = (id: number, x: number, y: number) => void;

export class Playback {
  private tracks = new Map<number, Track>();
  private renderCbs = new Map<number, RenderCb>();
  onVisualHex: ((id: number, q: number, r: number) => void) | null = null;

  push(d: DroneFrame) {
    let tr = this.tracks.get(d.id);
    if (!tr) {
      tr = { id: d.id, samples: [], f: 0, rate: 1, lastQ: d.q, lastR: d.r };
      this.tracks.set(d.id, tr);
      this.onVisualHex?.(d.id, d.q, d.r);
    }
    const last = tr.samples[tr.samples.length - 1];
    if (
      last &&
      last.x === d.x &&
      last.y === d.y &&
      last.q === d.q &&
      last.r === d.r
    ) {
      return;
    }

    const now = Date.now();
    if (last) {
      const gap = now - last.t;
      if (gap > 4000) {
        tr.rate = 1;
        tr.f = tr.samples.length - 1;
      } else {
        const g = Math.min(2500, Math.max(150, gap));
        const inst = 1000 / g;
        tr.rate = Math.min(8, Math.max(0.5, tr.rate * 0.4 + inst * 0.6));
      }
    }

    tr.samples.push({ x: d.x, y: d.y, q: d.q, r: d.r, t: now });
    if (tr.samples.length > 120) {
      const cut = tr.samples.length - 120;
      tr.samples.splice(0, cut);
      tr.f = Math.max(0, tr.f - cut);
    }
  }

  subscribe(id: number, cb: RenderCb) {
    this.renderCbs.set(id, cb);
    return () => {
      this.renderCbs.delete(id);
    };
  }

  tick(dt: number) {
    for (const tr of this.tracks.values()) {
      const maxIdx = tr.samples.length - 1;
      if (maxIdx < 0) continue;

      if (maxIdx - tr.f > 2) tr.f = maxIdx - 2;
      tr.f = Math.min(tr.f + tr.rate * dt, maxIdx);

      const i = Math.floor(tr.f);
      const a = tr.samples[i];
      const b = tr.samples[i + 1];
      let px: number;
      let py: number;
      if (a && b) {
        const k = tr.f - i;
        px = a.x + (b.x - a.x) * k;
        py = a.y + (b.y - a.y) * k;
      } else if (a) {
        px = a.x;
        py = a.y;
      } else {
        continue;
      }

      const q = Math.round(px / HEX_STEP_M);
      const r = Math.round(py / HEX_STEP_M);
      if (q !== tr.lastQ || r !== tr.lastR) {
        tr.lastQ = q;
        tr.lastR = r;
        this.onVisualHex?.(tr.id, q, r);
      }

      const cb = this.renderCbs.get(tr.id);
      if (cb) cb(tr.id, px, py);
    }
  }

  posOf(id: number): { x: number; y: number } | null {
    const tr = this.tracks.get(id);
    if (!tr?.samples.length) return null;
    const i = Math.floor(tr.f);
    const a = tr.samples[i];
    const b = tr.samples[i + 1];
    if (a && b) {
      const k = tr.f - i;
      return { x: a.x + (b.x - a.x) * k, y: a.y + (b.y - a.y) * k };
    }
    return a ? { x: a.x, y: a.y } : null;
  }
}
