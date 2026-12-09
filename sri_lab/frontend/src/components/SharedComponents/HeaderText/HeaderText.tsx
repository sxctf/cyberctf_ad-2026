import styles from "./HeaderText.module.css";

type HeaderTextProps = {
  upperText?: React.ReactNode;
  text: string;
  subText?: string;
};

const HeaderText = ({ upperText, text, subText }: HeaderTextProps) => {
  return (
    <div className={styles.headerContainer}>
      {upperText}
      <h1 className={styles.headerText}>{text}</h1>
      <p className={styles.headerSubText}>{subText}</p>
    </div>
  );
};

export default HeaderText;
