import { useEffect, useMemo, useRef, useState } from "react";
import { DroneChannel } from "./droneChannel";
import { BASE_HEX, HEX_STEP_M, hexKey } from "./hexGrid";
import type { ChannelStatus, DroneFrame } from "./types";

const initialDrones = (): Record<number, DroneFrame> => {
  const now = Date.now();
  const mk = (id: number): DroneFrame => ({
    id,
    t: 0,
    q: BASE_HEX.q,
    r: BASE_HEX.r,
    x: BASE_HEX.q * HEX_STEP_M,
    y: BASE_HEX.r * HEX_STEP_M,
    vx: 0,
    vy: 0,
    receivedAt: now
  });
  return { 1: mk(1), 2: mk(2) };
};

export const useDroneChannel = () => {
  const [status, setStatus] = useState<ChannelStatus>("connecting");
  const [frames, setFrames] =
    useState<Record<number, DroneFrame>>(initialDrones);
  const gotFirst = useRef(false);

  useEffect(() => {
    const channel = new DroneChannel({
      onStatus: setStatus,
      onFrame: (drones) => {
        setFrames((prev) => {
          const next = gotFirst.current ? { ...prev } : {};
          gotFirst.current = true;
          let changed = false;
          for (const d of drones) {
            const p = next[d.id];
            if (
              p &&
              p.t === d.t &&
              p.x === d.x &&
              p.y === d.y &&
              p.vx === d.vx &&
              p.vy === d.vy
            ) {
              continue;
            }
            next[d.id] = d;
            changed = true;
          }
          return changed ? next : prev;
        });
      }
    });
    channel.connect();
    return () => channel.dispose();
  }, []);

  const drones = useMemo(
    () => Object.values(frames).sort((a, b) => a.id - b.id),
    [frames]
  );
  return { status, drones, hexKeyOf: hexKey };
};
