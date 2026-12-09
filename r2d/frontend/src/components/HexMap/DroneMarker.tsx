import { useEffect, useRef } from "react";
import { cellToPx, metersToPx } from "@/features/drone/hexGrid";
import type { Playback } from "@/features/drone/playback";
import type { DroneFrame } from "@/features/drone/types";
import styles from "./HexMap.module.css";

interface Props {
  frame: DroneFrame;
  playback: Playback;
}

export const DroneMarker = ({ frame, playback }: Props) => {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const first = playback.posOf(frame.id);
    const src =
      first ??
      (frame.x !== 0 || frame.y !== 0 ? { x: frame.x, y: frame.y } : null);
    const smooth = src ? metersToPx(src.x, src.y) : cellToPx(frame.q, frame.r);

    if (ref.current) {
      ref.current.style.transform = `translate(${smooth.x}px, ${smooth.y}px)`;
    }

    return playback.subscribe(frame.id, (_id, x, y) => {
      const t = metersToPx(x, y);
      smooth.x += (t.x - smooth.x) * 0.35;
      smooth.y += (t.y - smooth.y) * 0.35;
      if (ref.current) {
        ref.current.style.transform = `translate(${smooth.x}px, ${smooth.y}px)`;
      }
    });
  }, [frame.id, playback]);

  return (
    <div ref={ref} className={styles.droneLayer}>
      <svg className={styles.droneSvg} viewBox="-32 -32 64 64">
        <title>{`Дрон #${frame.id} · ${frame.vx.toFixed(1)}, ${frame.vy.toFixed(1)} м/с`}</title>
        <circle className={styles.droneHalo} r={16} />
        <circle className={styles.droneBody} r={12} />
        <circle className={styles.droneRing} r={6.5} />
        <circle className={styles.droneCore} r={2.6} />
      </svg>
    </div>
  );
};
