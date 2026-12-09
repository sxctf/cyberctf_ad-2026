import styles from "./Overview.module.css";
import { useNotifications } from "@features/notifications/queries";
import { useNavigate } from "react-router-dom";
import { useAuthStore } from "@store/authStore";
import { useNotificationRead } from "@features/notifications/mutations";
import { useExperiments } from "@features/experiments/queries";
import {
  formatDateTime,
  formatDate,
  formatTime,
  formatWeekdayDayMonth,
} from "@/utils/utils";
import { useBookings } from "@features/bookings/queries";
import RedButton from "@components/SharedComponents/RedButton";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import HeaderText from "@components/SharedComponents/HeaderText";
import Loader from "@components/SharedComponents/Loader";
import ErrorMessage from "@components/SharedComponents/ErrorMessage";
import InfoMessage from "@components/SharedComponents/InfoMessage";

type UpperHeaderTextProps = {
  text: string;
};

const experimentStatusCoformity: Record<string, string> = {
  EXPERIMENT_STATUS_UNSPECIFIED: "Unspecified",
  EXPERIMENT_STATUS_PLANNED: "Planned",
  EXPERIMENT_STATUS_RUNNING: "Running",
  EXPERIMENT_STATUS_FAILED: "Failed",
  EXPERIMENT_STATUS_COMPLETED: "Completed",
};

const UpperHeaderText = ({ text }: UpperHeaderTextProps) => {
  return <p className={styles.upperHeaderText}>{text}</p>;
};

const Overview = () => {
  const markRead = useNotificationRead();
  const {
    experiments,
    isLoading: isLoadingExperiments,
    isError: isErrorExperiments,
    error: errorExperiments,
  } = useExperiments();
  const {
    notifications,
    isLoading: isLoadingNotifications,
    isError: isErrorNotifications,
    error: errorNotifications,
  } = useNotifications();
  const {
    bookings,
    isLoading: isLoadingBookings,
    isError: isErrorBookings,
    error: errorBookings,
  } = useBookings();

  const today = new Date().toString();

  const navigate = useNavigate();

  const unreadNotifications = notifications.filter(
    (notification) => notification.read === false,
  );

  const handleNotificationRead = (id: string) => {
    markRead.mutate(id);
  };

  return (
    <div className={styles.overviewContainer}>
      <section className={styles.overviewHeader}>
        <HeaderText
          text={`Welcome, ${useAuthStore.getState().user?.username}`}
          upperText={
            <UpperHeaderText text={`${formatWeekdayDayMonth(today)}`} />
          }
        />
        <div className={styles.overviewButtonMenu}>
          <TransparentButton
            buttonText="New experiment"
            onClickFunction={() => navigate("/experiments/new-experiment")}
          />
          <RedButton
            buttonText="Book a laboratory"
            onClickFunction={() => navigate("/laboratories")}
          />
        </div>
      </section>
      <section className={styles.infoSectionContainer}>
        <section className={styles.infoSection}>
          <header className={styles.infoSectionHeader}>
            <h2 className={styles.smallHeaderText}>Nearest bookings</h2>
            <p
              className={styles.infoSectionLink}
              onClick={() => navigate("/my-bookings")}
            >
              All bookings
            </p>
          </header>
          {isLoadingBookings && <Loader size={16} />}
          {isErrorBookings && (
            <ErrorMessage
              text={`Filed to load your bookings: ${errorBookings?.message}`}
            />
          )}
          {bookings.length === 0 && <InfoMessage text="No bookings yet" />}
          {bookings.map((booking) => (
            <div key={booking.id} className={styles.bookingContainer}>
              <div className={styles.bookingTextContainer}>
                <p className={styles.bookingUpperText}>
                  {formatDate(booking.startTime)}
                </p>
                <p className={styles.bookingBottomTextTime}>
                  {`${formatTime(booking.startTime)}-${formatTime(booking.endTime)}`}
                </p>
              </div>
              <div className={styles.bookingTextContainer}>
                <p className={styles.bookingUpperText}>{booking.labName}</p>
                <p className={styles.bookingBottomText}>
                  {!booking.purpose ? " — " : booking.purpose}
                </p>
              </div>
            </div>
          ))}
        </section>
        <section className={styles.infoSection}>
          <header className={styles.infoSectionHeader}>
            <h2 className={styles.smallHeaderText}>My experiments</h2>
            <p
              className={styles.infoSectionLink}
              onClick={() => navigate("/experiments")}
            >
              All experiments
            </p>
          </header>
          {isErrorExperiments && (
            <ErrorMessage
              text={`Filed to load experiments: ${errorExperiments?.message}`}
            />
          )}
          {isLoadingExperiments && <Loader size={16} />}
          {experiments.length === 0 && (
            <InfoMessage text="No experiments yet" />
          )}
          {experiments.map((exp) => (
            <div key={exp.id} className={styles.experimentContainer}>
              <div className={styles.experimentTitle}>{exp.title}</div>
              <div
                className={`${exp.status === "EXPERIMENT_STATUS_PLANNED" ? styles.experimentStatusDefault : exp.status === "EXPERIMENT_STATUS_GOING" ? styles.experimentStatusGoing : exp.status === "EXPERIMENT_STATUS_COMPLETED" ? styles.experimentStatusCompleted : styles.experimentStatusDefault}`}
              >
                {experimentStatusCoformity[exp.status] ?? exp.status}
              </div>
              <div className={styles.experimentBottomTextContainer}>
                <p className={styles.experimentText}>
                  {exp.labId} · {formatDateTime(exp.createdAt)}
                </p>
              </div>
            </div>
          ))}
        </section>
        <section className={styles.infoSection}>
          <header className={styles.infoSectionHeader}>
            <h2 className={styles.smallHeaderText}>Unread notifications</h2>
            <p
              className={styles.infoSectionLink}
              onClick={() => navigate("/notifications")}
            >
              All notifications
            </p>
          </header>
          {isErrorNotifications && (
            <ErrorMessage
              text={`Filed to load notifications% ${errorNotifications?.message}`}
            />
          )}
          {isLoadingNotifications && <Loader size={16} />}
          {unreadNotifications.length === 0 && (
            <InfoMessage text="No notifications yet" />
          )}
          {unreadNotifications.map((notification) => (
            <div key={notification.id} className={styles.unreadNotification}>
              <div className={styles.redBlock}></div>
              <div className={styles.textContainer}>
                <p className={styles.reminderDescription}>
                  {formatDateTime(notification.remindAt)}
                </p>
                <p className={styles.reminderTitle}>{notification.title}</p>
                <button
                  className={styles.reminderButton}
                  onClick={() => handleNotificationRead(notification.id)}
                >
                  Mark as read
                </button>
              </div>
            </div>
          ))}
        </section>
      </section>
    </div>
  );
};

export default Overview;
