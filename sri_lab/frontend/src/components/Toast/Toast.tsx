import styles from "./Toast.module.css";
import { X, CircleAlert, CircleCheck } from "lucide-react";
import { useToastStore } from "@store/toastStore";
import type { Toast as ToastType } from "@store/toastStore";

type ToastProps = {
  toast: ToastType;
};

const Toast = ({ toast }: ToastProps) => {
  const removeToast = useToastStore((s) => s.removeToast);

  return (
    <div
      className={`${toast.type === "success" ? styles.toastContainer : styles.toastContainerError}`}
    >
      {toast.type === "error" ? (
        <CircleAlert
          width={18}
          height={18}
          strokeWidth={2}
          color="var(--color-red)"
        />
      ) : (
        <CircleCheck
          width={18}
          height={18}
          strokeWidth={2}
          color="var(--color-grey)"
        />
      )}
      <p className={styles.toastMessage}>{toast.message}</p>
      <button
        type="button"
        onClick={() => removeToast(toast.id)}
        className={styles.toastButton}
      >
        <X width={18} height={18} strokeWidth={2} color="var(--color-grey)" />
      </button>
    </div>
  );
};

export default Toast;
