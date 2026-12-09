import styles from "./Toaster.module.css";
import { useToastStore } from "@store/toastStore";
import Toast from "@components/Toast";

const Toaster = () => {
  const toaster = useToastStore((s) => s.toasts);

  return (
    <div className={styles.toasterContainer}>
      {toaster.map((toast) => (
        <Toast key={toast.id} toast={toast} />
      ))}
    </div>
  );
};

export default Toaster;
