import { hexPoints } from "@/features/drone/hexGrid";
import styles from "./Legend.module.css";

const HEX = hexPoints(0, 0, 12);
const HEX_INNER = hexPoints(0, 0, 7);

export const Legend = () => (
  <aside className={styles.legend}>
    <span className={styles.title}>Легенда</span>

    <div className={styles.row}>
      <svg className={styles.swatch} viewBox="-16 -16 32 32">
        <circle className={styles.droneHalo} r={12} />
        <circle className={styles.droneBody} r={8} />
        <circle className={styles.droneRing} r={4.2} />
        <circle className={styles.droneCore} r={1.8} />
      </svg>
      <span className={styles.label}>Дрон</span>
    </div>

    <div className={styles.row}>
      <svg className={styles.swatch} viewBox="-16 -16 32 32">
        <defs>
          <radialGradient id="legendBaseGrad" cx="50%" cy="42%" r="75%">
            <stop offset="0%" stopColor="#4b5663" />
            <stop offset="55%" stopColor="#39434e" />
            <stop offset="100%" stopColor="#2a323b" />
          </radialGradient>
        </defs>
        <polygon className={styles.baseHex} points={HEX} />
        <polygon className={styles.baseInner} points={HEX_INNER} />
        <circle className={styles.baseCore} r={2.4} />
      </svg>
      <span className={styles.label}>База</span>
    </div>

    <div className={styles.row}>
      <svg className={styles.swatch} viewBox="-16 -16 32 32">
        <polygon className={styles.emptyHex} points={HEX} />
      </svg>
      <span className={styles.label}>Пустой гекс</span>
    </div>

    <div className={styles.row}>
      <svg className={styles.swatch} viewBox="-16 -16 32 32">
        <polygon className={styles.exploredHex} points={HEX} />
      </svg>
      <span className={styles.label}>Исследованный гекс</span>
    </div>
  </aside>
);
