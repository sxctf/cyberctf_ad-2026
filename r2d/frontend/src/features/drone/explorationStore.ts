import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import { BASE_HEX, GRID_KEYS, hexKey } from "./hexGrid";
import type { HexVariant } from "./types";

interface ExplorationState {
  explored: Record<string, HexVariant>;
  markExplored: (key: string, variant: HexVariant) => void;
  reset: () => void;
}

const baseKey = hexKey(BASE_HEX.q, BASE_HEX.r);
const initialExplored = (): Record<string, HexVariant> => ({
  [baseKey]: "base"
});

export const useExplorationStore = create<ExplorationState>()(
  persist(
    (set) => ({
      explored: initialExplored(),
      markExplored: (key, variant) =>
        set((s) =>
          s.explored[key] ? s : { explored: { ...s.explored, [key]: variant } }
        ),
      reset: () => set({ explored: initialExplored() })
    }),
    {
      name: "nora-exploration",
      version: 1,
      storage: createJSONStorage(() => localStorage),
      partialize: (s) => ({ explored: s.explored }),
      merge: (persisted, current) => {
        const raw =
          (persisted as { explored?: Record<string, HexVariant> } | undefined)
            ?.explored ?? {};
        const clean: Record<string, HexVariant> = { ...current.explored };
        for (const [k, v] of Object.entries(raw)) {
          if (GRID_KEYS.has(k) && v) clean[k] = v;
        }
        clean[baseKey] = "base";
        return { ...current, explored: clean };
      }
    }
  )
);
