import styles from "./SRILogo.module.css";

const SRILogo = () => {
  return (
    <div className={styles.leftSectionHeaderTextContainer}>
      <div className={styles.boldGolosText}>Lab Portal</div>
      <span className={styles.smallThinText}>
        Scientific Research Institute
      </span>
    </div>
  );
};

export default SRILogo;
