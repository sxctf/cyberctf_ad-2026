import { memo } from "react";
import {
  HEX_INSET,
  HEX_SIZE,
  cellToPx,
  hexPoints
} from "@/features/drone/hexGrid";
import type { Axial, HexVariant, ScanInfo } from "@/features/drone/types";
import styles from "./HexMap.module.css";

interface Props {
  cell: Axial;
  variant?: HexVariant;
  scan?: ScanInfo;
}

export const HexCell = memo(function HexCell({ cell, variant, scan }: Props) {
  const { x, y } = cellToPx(cell.q, cell.r);
  const points = hexPoints(x, y, HEX_SIZE * HEX_INSET);

  return (
    <g>
      <polygon
        className={`${styles.hex} ${scan ? styles.hexScanning : ""}`}
        points={points}
      />
      {variant === "base" && (
        <>
          <polygon
            className={styles.baseGlow}
            points={hexPoints(x, y, HEX_SIZE * 1.18)}
          />
          <polygon className={styles.vBase} points={points} />
          <polygon
            className={styles.baseInner}
            points={hexPoints(x, y, HEX_SIZE * HEX_INSET * 0.6)}
          />
        </>
      )}
      {variant && variant !== "base" && (
        <polygon className={styles[`v-${variant}`]} points={points} />
      )}
    </g>
  );
});
