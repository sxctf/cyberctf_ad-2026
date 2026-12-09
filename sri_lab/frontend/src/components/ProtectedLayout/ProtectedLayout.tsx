import styles from "./ProtectedLayout.module.css";
import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAuthStore } from "@store/authStore";
import Header from "@components/Header";
import Footer from "@components/Footer";

const ProtectedLayout = () => {
  const isAuthed = useAuthStore((s) => s.isAuthenticated());
  const location = useLocation();

  if (!isAuthed) {
    return (
      <Navigate
        to="/authorization"
        state={{ from: location.pathname }}
        replace
      />
    );
  }

  return (
    <div className={styles.layout}>
      <Header />
      <main className={styles.main}>
        <Outlet />
      </main>
      <Footer />
    </div>
  );
};

export default ProtectedLayout;
