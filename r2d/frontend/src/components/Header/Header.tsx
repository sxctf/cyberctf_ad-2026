import styles from "./Header.module.css";

export const Header = () => (
  <header className={styles.bar}>
    <div className={styles.brand}>
      <span className={styles.brandMark} />
      <span className={styles.brandName}>НОРА</span>
    </div>
    <div />
  </header>
);
