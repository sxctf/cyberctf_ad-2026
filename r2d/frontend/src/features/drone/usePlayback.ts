import { useEffect, useMemo, useRef, useState } from "react";
import { Playback } from "./playback";
import type { DroneFrame, HexEntity } from "./types";

export const usePlayback = (drones: DroneFrame[]) => {
  const pbRef = useRef<Playback | null>(null);
  if (!pbRef.current) pbRef.current = new Playback();
  const pb = pbRef.current;

  const [visual, setVisual] = useState<Record<number, HexEntity>>({});

  useEffect(() => {
    pb.onVisualHex = (id, q, r) =>
      setVisual((prev) =>
        prev[id]?.q === q && prev[id]?.r === r
          ? prev
          : { ...prev, [id]: { id, q, r } }
      );
    return () => {
      pb.onVisualHex = null;
    };
  }, [pb]);

  useEffect(() => {
    for (const d of drones) pb.push(d);
  }, [drones, pb]);

  useEffect(() => {
    let raf = 0;
    let last = performance.now();
    const loop = (now: number) => {
      const dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      pb.tick(dt);
      raf = requestAnimationFrame(loop);
    };
    raf = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(raf);
  }, [pb]);

  const visualDrones = useMemo(() => Object.values(visual), [visual]);

  return { playback: pb, visualDrones };
};
