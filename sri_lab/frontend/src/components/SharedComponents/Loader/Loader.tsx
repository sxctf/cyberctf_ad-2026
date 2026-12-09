import { LoaderCircle } from "lucide-react";
import styles from "./Loader.module.css";

type LoaderProps = {
  size: number;
};

const Loader = ({ size }: LoaderProps) => {
  return <LoaderCircle className={styles.spin} size={size} />;
};

export default Loader;
