import { HexMap } from "@/components/HexMap";
import { Legend } from "@/components/Legend";
import { useDroneChannel } from "@/features/drone/useDroneChannel";
import { useExploration } from "@/features/drone/useExploration";
import { usePlayback } from "@/features/drone/usePlayback";
import { GRID } from "@/features/drone/hexGrid";
import styles from "./MapPage.module.css";

const STATUS_LABEL = {
  open: "Канал активен",
  connecting: "Подключение…",
  closed: "Нет связи"
} as const;

export const MapPage = () => {
  const { status, drones } = useDroneChannel();
  const { playback, visualDrones } = usePlayback(drones);
  const { explored, scanning } = useExploration(visualDrones);

  return (
    <section className={styles.panel}>
      <header className={styles.head}>
        <span className={styles.chip}>Карта разведки</span>
        <span className={styles.grow} />
        <span className={styles.chipMono}>
          Сканируется {Object.keys(scanning).length}
        </span>
        <span className={styles.chipMono}>
          Открыто {Object.keys(explored).length}/{GRID.length}
        </span>
        <span className={`${styles.chipMono} ${styles[status]}`}>
          <i className={styles.dot} />
          {STATUS_LABEL[status]}
        </span>
      </header>
      <div className={styles.body}>
        <div className={styles.mapWrap}>
          <HexMap
            drones={drones}
            playback={playback}
            explored={explored}
            scanning={scanning}
          />
        </div>
        <Legend />
      </div>
    </section>
  );
};
