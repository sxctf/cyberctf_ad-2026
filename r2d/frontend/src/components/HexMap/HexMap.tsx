import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  BASE_HEX,
  GRID,
  HEX_INSET,
  HEX_SIZE,
  WORLD_BOUNDS,
  cellToPx,
  hexKey,
  hexPoints
} from "@/features/drone/hexGrid";
import type { DroneFrame, HexVariant, ScanInfo } from "@/features/drone/types";
import { DroneMarker } from "./DroneMarker";
import { HexCell } from "./HexCell";
import { ScanOverlay } from "./ScanOverlay";
import styles from "./HexMap.module.css";
import { Playback } from "@/features/drone/playback";

interface Props {
  drones: DroneFrame[];
  explored: Record<string, HexVariant>;
  scanning: Record<string, ScanInfo>;
  playback: Playback;
}

interface Flash {
  key: string;
  x: number;
  y: number;
  v: HexVariant;
  born: number;
}

const MIN_SCALE = 0.4;
const MAX_SCALE = 3;

const BaseBeacon = () => {
  const base = cellToPx(BASE_HEX.q, BASE_HEX.r);
  return (
    <div
      className={styles.fxItem}
      style={{ transform: `translate(${base.x}px, ${base.y}px)` }}
    >
      <svg className={styles.fxSvg} viewBox="-45 -45 90 90">
        <circle className={styles.basePing} r={14} />
        <circle
          className={styles.basePing}
          r={14}
          style={{ animationDelay: "1.2s" }}
        />
        <g className={styles.baseSpin}>
          <circle className={styles.baseRing} r={24} />
        </g>
        <circle className={styles.baseCoreHalo} r={8} />
        <circle className={styles.baseCore} r={4.5} />
        <text className={styles.baseLabel} y={38}>

        </text>
      </svg>
    </div>
  );
};

export const HexMap = ({ drones, explored, scanning, playback }: Props) => {
  const wrapRef = useRef<HTMLDivElement>(null);
  const worldRef = useRef<HTMLDivElement>(null);
  const view = useRef({ tx: 0, ty: 0, scale: 1, ready: false });
  const drag = useRef<{
    px: number;
    py: number;
    tx: number;
    ty: number;
  } | null>(null);
  const [grabbing, setGrabbing] = useState(false);
  const [flashes, setFlashes] = useState<Flash[]>([]);
  const prevExplored = useRef(explored);

  const apply = () => {
    const v = view.current;
    if (worldRef.current) {
      worldRef.current.style.transform = `translate(${v.tx}px, ${v.ty}px) scale(${v.scale})`;
    }
  };

  useLayoutEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const center = () => {
      if (view.current.ready) return;
      const base = cellToPx(BASE_HEX.q, BASE_HEX.r);
      view.current.tx = el.clientWidth / 2 - base.x;
      view.current.ty = el.clientHeight / 2 - base.y;
      view.current.ready = true;
      apply();
    };
    center();
    const ro = new ResizeObserver(center);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const rect = el.getBoundingClientRect();
      zoomAt(
        e.clientX - rect.left,
        e.clientY - rect.top,
        Math.exp(-e.deltaY * 0.0015)
      );
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  const zoomAt = (mx: number, my: number, factor: number) => {
    const v = view.current;
    const next = Math.min(MAX_SCALE, Math.max(MIN_SCALE, v.scale * factor));
    const k = next / v.scale;
    v.tx = mx - (mx - v.tx) * k;
    v.ty = my - (my - v.ty) * k;
    v.scale = next;
    apply();
  };

  const zoomCenter = (f: number) => {
    const el = wrapRef.current;
    if (el) zoomAt(el.clientWidth / 2, el.clientHeight / 2, f);
  };

  const resetView = () => {
    const el = wrapRef.current;
    if (!el) return;
    view.current.scale = 1;
    const base = cellToPx(BASE_HEX.q, BASE_HEX.r);
    view.current.tx = el.clientWidth / 2 - base.x;
    view.current.ty = el.clientHeight / 2 - base.y;
    apply();
  };

  useEffect(() => {
    const prev = prevExplored.current;
    if (prev === explored) return;
    prevExplored.current = explored;
    const added = Object.entries(explored).filter(([k]) => !prev[k]);
    if (!added.length) return;
    const items = added.map(([k, v]) => {
      const [q, r] = k.split(":").map(Number);
      const { x, y } = cellToPx(q, r);
      return { key: k, x, y, v, born: Date.now() };
    });
    setFlashes((f) => [...f, ...items]);
    const t = window.setTimeout(
      () => setFlashes((f) => f.filter((i) => Date.now() - i.born < 900)),
      900
    );
    return () => window.clearTimeout(t);
  }, [explored]);

  const hexLayer = useMemo(
    () => (
      <g>
        {GRID.map((cell) => {
          const key = hexKey(cell.q, cell.r);
          return (
            <HexCell
              key={key}
              cell={cell}
              variant={explored[key]}
              scan={scanning[key]}
            />
          );
        })}
      </g>
    ),
    [explored, scanning]
  );

  const scans = useMemo(
    () =>
      Object.entries(scanning).map(([key, s]) => {
        const [q, r] = key.split(":").map(Number);
        const { x, y } = cellToPx(q, r);
        return { key, x, y, startedAt: s.startedAt };
      }),
    [scanning]
  );

  const onPointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = {
      px: e.clientX,
      py: e.clientY,
      tx: view.current.tx,
      ty: view.current.ty
    };
    setGrabbing(true);
  };
  const onPointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!drag.current) return;
    view.current.tx = drag.current.tx + (e.clientX - drag.current.px);
    view.current.ty = drag.current.ty + (e.clientY - drag.current.py);
    apply();
  };
  const onPointerUp = (e: React.PointerEvent<HTMLDivElement>) => {
    drag.current = null;
    setGrabbing(false);
    e.currentTarget.releasePointerCapture(e.pointerId);
  };

  return (
    <div
      ref={wrapRef}
      className={`${styles.viewport} ${grabbing ? styles.grabbing : ""}`}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={onPointerUp}
    >
      <div ref={worldRef} className={styles.world}>
        <svg
          className={styles.hexSvg}
          style={{ left: WORLD_BOUNDS.minX, top: WORLD_BOUNDS.minY }}
          width={WORLD_BOUNDS.w}
          height={WORLD_BOUNDS.h}
          viewBox={`${WORLD_BOUNDS.minX} ${WORLD_BOUNDS.minY} ${WORLD_BOUNDS.w} ${WORLD_BOUNDS.h}`}
        >
          <defs>
            <radialGradient id="baseGrad" cx="50%" cy="42%" r="75%">
              <stop offset="0%" stopColor="#4b5663" />
              <stop offset="55%" stopColor="#39434e" />
              <stop offset="100%" stopColor="#2a323b" />
            </radialGradient>
            <radialGradient id="baseGlow" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stopColor="rgba(195,48,39,0.30)" />
              <stop offset="70%" stopColor="rgba(195,48,39,0.10)" />
              <stop offset="100%" stopColor="rgba(195,48,39,0)" />
            </radialGradient>
          </defs>
          {hexLayer}
        </svg>
        <BaseBeacon />

        {flashes.map((f) => (
          <div
            key={`${f.key}:${f.born}`}
            className={styles.fxItem}
            style={{ transform: `translate(${f.x}px, ${f.y}px)` }}
          >
            <svg className={styles.fxSvg} viewBox="-45 -45 90 90">
              <polygon
                className={`${styles.reveal} ${styles[`v-${f.v}`]}`}
                points={hexPoints(0, 0, HEX_SIZE * HEX_INSET)}
              />
              {f.v !== "base" && (
                <circle className={styles.revealRing} r={HEX_SIZE * 0.8} />
              )}
            </svg>
          </div>
        ))}

        {scans.map((s) => (
          <div
            key={s.key}
            className={styles.fxItem}
            style={{ transform: `translate(${s.x}px, ${s.y}px)` }}
          >
            <svg className={styles.fxSvg} viewBox="-45 -45 90 90">
              <ScanOverlay startedAt={s.startedAt} />
            </svg>
          </div>
        ))}

        {drones.map((d) => (
          <DroneMarker key={d.id} frame={d} playback={playback} />
        ))}
      </div>

      <div
        className={styles.controls}
        onPointerDown={(e) => e.stopPropagation()}
      >
        <button
          className={styles.ctrl}
          onClick={() => zoomCenter(1.25)}
          title="Приблизить"
        >
          +
        </button>
        <button
          className={styles.ctrl}
          onClick={() => zoomCenter(0.8)}
          title="Отдалить"
        >
          −
        </button>
        <button
          className={styles.ctrl}
          onClick={resetView}
          title="Центрировать на базе"
        >
          ⌖
        </button>
      </div>
      <span className={styles.hint}>ЛКМ — перемещение · колесо — масштаб</span>
    </div>
  );
};
