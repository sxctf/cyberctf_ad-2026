import styles from "./ErrorMessage.module.css";

type ErrorMessageProps = {
  text: string;
};

const ErrorMessage = ({ text }: ErrorMessageProps) => {
  return <p className={styles.errorMessageText}>{text}</p>;
};

export default ErrorMessage;
