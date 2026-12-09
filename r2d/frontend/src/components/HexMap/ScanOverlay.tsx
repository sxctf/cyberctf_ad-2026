import { useEffect, useState } from "react";
import { SCAN_MS } from "@/features/drone/hexGrid";
import styles from "./HexMap.module.css";

interface Props {
  startedAt: number;
}

const R = 20;
const C = 2 * Math.PI * R;

export const ScanOverlay = ({ startedAt }: Props) => {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = window.setInterval(() => setNow(Date.now()), 100);
    return () => window.clearInterval(t);
  }, []);

  const elapsed = now - startedAt;
  const progress = Math.min(1, elapsed / SCAN_MS);
  const left = Math.max(0, (SCAN_MS - elapsed) / 1000);

  return (
    <g className={styles.overlay}>
      <circle className={styles.orbit} r={26} />
      <circle className={styles.ringBg} r={R} />
      <circle
        className={styles.ringFg}
        r={R}
        strokeDasharray={C}
        strokeDashoffset={C * (1 - progress)}
      />
      <text className={styles.countdown} y={30}>
        {left.toFixed(1)}
      </text>
    </g>
  );
};
