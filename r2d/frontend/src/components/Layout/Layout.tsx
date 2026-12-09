import type { FC, ReactNode } from "react";
import { Header } from "@/components/Header";
import styles from "./Layout.module.css";

interface Props {
  children: ReactNode;
}

export const Layout: FC<Props> = ({ children }) => (
  <div className={styles.app}>
    <Header />
    <main className={styles.content}>{children}</main>
  </div>
);
