import styles from "./RedButton.module.css";
import { MoveUp } from "lucide-react";

type RedButtonProps = {
  buttonText: string;
  onClickFunction: () => void;
  disabled?: boolean;
  isLoading?: boolean;
};

const RedButton = ({
  buttonText,
  onClickFunction,
  disabled = false,
  isLoading = false,
}: RedButtonProps) => {
  return (
    <button
      type="button"
      className={styles.button}
      onClick={onClickFunction}
      disabled={isLoading || disabled}
    >
      {isLoading ? "..." : buttonText} <MoveUp className={styles.arrow} />
    </button>
  );
};

export default RedButton;
