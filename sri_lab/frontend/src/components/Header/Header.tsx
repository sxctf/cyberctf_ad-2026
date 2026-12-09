import styles from "./Header.module.css";
import { Bell, LogOut } from "lucide-react";
import { NavLink } from "react-router-dom";
import { useAuthStore } from "@store/authStore";
import { useNotifications } from "@features/notifications/queries";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import SRILogo from "@components/SharedComponents/SRILogo";

const navItems = [
  { to: "/overview", label: "Overview" },
  { to: "/laboratories", label: "Laboratories" },
  { to: "/my-bookings", label: "My bookings" },
  { to: "/experiments", label: "Experiments" },
  { to: "/notifications", label: "Notifications" },
];

const adminItem = { to: "/admin", label: "Administration" };

const roleCoformity: Record<string, string> = {
  ROLE_RESEARCHER: "Researcher",
  ROLE_ADMIN: "Admin",
  ROLE_UNSPECIFIED: "Unknown role",
};

const getRole = (role: string): string => roleCoformity[role] ?? role;

const Header = () => {
  const { notifications } = useNotifications();

  let unreadNotifications = notifications.filter(
    (notifications) => notifications.read === false,
  );

  const createInitials = () => {
    const name = useAuthStore.getState().user?.username;
    if (!name) return "";

    const parts = name.split(" ").filter(Boolean);

    if (parts.length === 2) {
      return parts
        .map((w) => w[0])
        .join("")
        .toUpperCase();
    }

    return parts[0]?.[0]?.toUpperCase() ?? "";
  };

  const handleLogout = () => {
    useAuthStore.getState().logout();
  };

  return (
    <div className={styles.mainHeaderContainer}>
      <div className={styles.headerContainer}>
        <span className={styles.header}>
          <span className={styles.headerLogo}>SRLab</span>
          <SRILogo />
        </span>
        <span className={styles.userHeaderPart}>
          <div className={styles.notificationButton}>
            <Bell
              width={16}
              height={16}
              strokeWidth={1}
              color="rgb(96, 93, 93)"
            />
            {unreadNotifications.length !== 0 && (
              <span className={styles.unreadNotificationsNumberPreview}>
                {unreadNotifications.length}
              </span>
            )}
          </div>

          <span className={styles.userSymbols}>{createInitials()}</span>

          <div className={styles.profileTextBlock}>
            <p className={styles.profileUsername}>
              {useAuthStore.getState().user?.username}
            </p>
            <p className={styles.profileUserRole}>
              {getRole(useAuthStore.getState().user?.role ?? "")} ·{" "}
              <span className={styles.profileUserDisplayName}>
                {useAuthStore.getState().user?.displayName}
              </span>
            </p>
          </div>

          <TransparentButton
            buttonText="Logout"
            onClickFunction={handleLogout}
            icon={
              <LogOut
                width={18}
                height={18}
                strokeWidth={1}
                color="var(--color-grey)"
              />
            }
          />
        </span>
      </div>
      <header>
        <nav className={styles.navbar}>
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                `${styles.navbarItem} ${isActive ? styles.navbarItemActive : ""}`
              }
            >
              {item.label}
              {item.label === "Notifications" &&
                unreadNotifications.length > 0 && (
                  <span className={styles.unreadNotificationsNumber}>
                    {unreadNotifications.length}
                  </span>
                )}
            </NavLink>
          ))}
          {useAuthStore.getState().user?.role === "ROLE_ADMIN" && (
            <NavLink
              to={adminItem.to}
              className={({ isActive }) =>
                `${styles.navbarItem} ${isActive ? styles.navbarItemActive : ""}`
              }
            >
              {adminItem.label}
            </NavLink>
          )}
        </nav>
      </header>
    </div>
  );
};

export default Header;
