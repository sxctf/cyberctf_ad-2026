import styles from "./InfoMessage.module.css";

type InfoMessageProps = {
  text: string;
};

const InfoMessage = ({ text }: InfoMessageProps) => {
  return <p className={styles.infoMessageText}>{text}</p>;
};

export default InfoMessage;
