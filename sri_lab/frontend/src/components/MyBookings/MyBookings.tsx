import styles from "./MyBookings.module.css";
import RedButton from "@components/SharedComponents/RedButton";
import { useNavigate } from "react-router-dom";
import { useBookings } from "@features/bookings/queries";
import Table from "@components/SharedComponents/Table";
import HeaderText from "@components/SharedComponents/HeaderText";
import ErrorMessage from "@components/SharedComponents/ErrorMessage";

const MyBookings = () => {
  const navigate = useNavigate();
  const { bookings, isLoading, isError, error } = useBookings();

  return (
    <div className={styles.myBookingsContainer}>
      <header className={styles.myBookingsHeader}>
        <HeaderText
          text="My bookings"
          subText="Upcoming bookings can be cancelled before they end"
        />
        <RedButton
          buttonText="New booking"
          onClickFunction={() => navigate("/laboratories")}
        />
      </header>
      <section className={styles.myExpSection}>
        {isError ? (
          <ErrorMessage
            text={`Failed to load your bookings: ${error?.message ?? "Unknown error"}`}
          />
        ) : (
          <Table
            headRow={["TIME", "LABORATORY", "PURPOSE", "ACCESS", "STATUS"]}
            variant="bookings"
            isLoading={isLoading}
            isError={isError}
            body={bookings}
          />
        )}
      </section>
    </div>
  );
};

export default MyBookings;
