import type { ButtonHTMLAttributes, FC } from "react";
import { useRef } from "react";
import styles from "./Button.module.css";

type Props = ButtonHTMLAttributes<HTMLButtonElement>;

export const Button: FC<Props> = ({
  type = "button",
  className = "",
  children,
  onPointerDown,
  onClick,
  ...rest
}) => {
  const ref = useRef<HTMLButtonElement>(null);

  const playPress = () => {
    const el = ref.current;
    if (!el) return;
    el.classList.remove(styles.pressed);
    void el.offsetWidth;
    el.classList.add(styles.pressed);
  };

  return (
    <button
      ref={ref}
      type={type}
      className={`${styles.button} ${className}`}
      onPointerDown={(e) => {
        playPress();
        onPointerDown?.(e);
      }}
      onClick={(e) => {
        if (e.detail === 0) playPress();
        onClick?.(e);
      }}
      onAnimationEnd={(e) => e.currentTarget.classList.remove(styles.pressed)}
      {...rest}
    >
      {children}
    </button>
  );
};
