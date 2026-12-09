import { useEffect, useRef, useState } from "react";
import { GRID_KEYS, SCAN_MS, hexKey, variantFor } from "./hexGrid";
import { useExplorationStore } from "./explorationStore";
import type { HexEntity, ScanInfo } from "./types";

export const useExploration = (drones: HexEntity[]) => {
  const explored = useExplorationStore((s) => s.explored);
  const [scanning, setScanning] = useState<Record<string, ScanInfo>>({});

  const scanningRef = useRef(scanning);
  const exploredRef = useRef(explored);
  const droneHexRef = useRef<Record<number, string>>({});
  scanningRef.current = scanning;
  exploredRef.current = explored;

  useEffect(() => {
    const occupied = new Map<string, number[]>();
    for (const d of drones) {
      const k = hexKey(d.q, d.r);
      occupied.set(k, [...(occupied.get(k) ?? []), d.id]);
    }

    const next = { ...scanningRef.current };
    const newHex: Record<number, string> = {};
    for (const d of drones) newHex[d.id] = hexKey(d.q, d.r);

    let changed = false;

    for (const [idStr, key] of Object.entries(droneHexRef.current)) {
      const id = Number(idStr);
      if (newHex[id] === key) continue;
      const scan = next[key];
      if (scan?.droneId === id) {
        const others = (occupied.get(key) ?? []).filter((x) => x !== id);
        if (others.length) next[key] = { ...scan, droneId: others[0] };
        else delete next[key];
        changed = true;
      }
    }

    for (const d of drones) {
      const key = newHex[d.id];
      if (droneHexRef.current[d.id] === key) continue;
      if (!GRID_KEYS.has(key)) continue;
      if (!exploredRef.current[key] && !next[key]) {
        next[key] = { droneId: d.id, startedAt: Date.now() };
        changed = true;
      }
    }

    droneHexRef.current = newHex;
    if (changed) setScanning(next);
  }, [drones]);

  useEffect(() => {
    const timer = window.setInterval(() => {
      const now = Date.now();
      const due = Object.entries(scanningRef.current).filter(
        ([, s]) => now - s.startedAt >= SCAN_MS
      );
      if (!due.length) return;

      const store = useExplorationStore.getState();
      for (const [key] of due) {
        const [q, r] = key.split(":").map(Number);
        store.markExplored(key, variantFor(q, r));
      }
      setScanning((prev) => {
        const next = { ...prev };
        for (const [key, s] of due) {
          if (next[key]?.startedAt === s.startedAt) delete next[key];
        }
        return next;
      });
    }, 150);
    return () => window.clearInterval(timer);
  }, []);

  return { explored, scanning };
};
