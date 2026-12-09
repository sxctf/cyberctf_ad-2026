import styles from "./TransparentButton.module.css";

type TransparentButtonProps = {
  icon?: React.ReactNode;
  buttonText: string;
  onClickFunction: () => void;
  disabled?: boolean;
  isLoading?: boolean;
};

const TransparentButton = ({
  icon,
  buttonText,
  onClickFunction,
  disabled = false,
  isLoading = false,
}: TransparentButtonProps) => {
  return (
    <button
      type="button"
      className={styles.transparentButton}
      onClick={onClickFunction}
      disabled={isLoading || disabled}
    >
      {icon}
      {isLoading ? "..." : buttonText}
    </button>
  );
};

export default TransparentButton;
