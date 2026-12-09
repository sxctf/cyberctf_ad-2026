import styles from "./Table.module.css";
import type { Experiment } from "@/features/experiments/types";
import type { Booking } from "@/features/bookings/types";
import { formatDateTime, formatTime } from "@/utils/utils";
import Loader from "@/components/SharedComponents/Loader";
import ErrorMessage from "@/components/SharedComponents/ErrorMessage";
import InfoMessage from "@/components/SharedComponents/InfoMessage";

const expStatusLabels: Record<string, string> = {
  EXPERIMENT_STATUS_UNSPECIFIED: "Unspecified",
  EXPERIMENT_STATUS_PLANNED: "Planned",
  EXPERIMENT_STATUS_RUNNING: "Running",
  EXPERIMENT_STATUS_COMPLETED: "Completed",
  EXPERIMENT_STATUS_FAILED: "Failed",
};

const bookingStatusLabels: Record<string, string> = {
  BOOKING_STATUS_ACTIVE: "Active",
  BOOKING_STATUS_CANCELED: "Canceled",
  BOOKING_STATUS_UNSPECIFIED: "Unspecified",
};

const visibilityStatus: Record<string, string> = {
  VISIBILITY_PUBLIC: "Public",
  VISIBILITY_PRIVATE: "Private",
};

const getExperimentStatusLabel = (status: string): string =>
  expStatusLabels[status] ?? status;

const getBookingStatusLabel = (status: string): string =>
  bookingStatusLabels[status] ?? status;

const getVisibilityStatus = (status: string): string =>
  visibilityStatus[status] ?? status;

type BaseProp = {
  headRow: string[];
  isLoading: boolean;
  isError: boolean;
};

type ExperimentsTableProps = BaseProp & {
  variant: "experiments";
  body: Experiment[];
};

type BookingsTabelProps = BaseProp & {
  variant: "bookings";
  body: Booking[];
};

type BookingTablePropsAdmin = BaseProp & {
  variant: "bookingsForAdmin";
  body: Booking[];
};

type TableProps =
  | ExperimentsTableProps
  | BookingsTabelProps
  | BookingTablePropsAdmin;

const Table = ({ headRow, variant, isLoading, isError, body }: TableProps) => {
  if (isLoading) {
    return <Loader size={32} />;
  }

  if (isError) {
    return <ErrorMessage text="Failed to load table" />;
  }

  if (body.length === 0) {
    return <InfoMessage text="No experiments yet" />;
  }

  return (
    <table className={styles.table}>
      <thead className={styles.tableHead}>
        <tr className={styles.tableHeadRow}>
          {headRow.map((header) => (
            <th className={styles.tableHeadCell}>{header}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {variant === "bookings"
          ? body.map((booking) => (
              <tr key={booking.id} className={styles.tableBodyRow}>
                <td
                  className={styles.tableBodyCell}
                >{`${formatTime(booking.startTime)} - ${formatTime(booking.endTime)}`}</td>
                <td className={styles.tableBodyCell}>{booking.labName}</td>
                <td className={styles.tableBodyCell}>
                  {booking.purpose || " — "}
                </td>
                <td className={styles.tableBodyCell}>
                  {booking.accessNote || " — "}
                </td>
                <td className={styles.tableBodyCell}>
                  {getBookingStatusLabel(booking.status)}
                </td>
              </tr>
            ))
          : variant === "bookingsForAdmin"
            ? body.map((bookingForAdmin) => (
                <tr key={bookingForAdmin.id} className={styles.tableBodyRow}>
                  <td
                    className={styles.tableBodyCell}
                  >{`${formatTime(bookingForAdmin.startTime)} - ${formatTime(bookingForAdmin.endTime)}`}</td>
                  <td className={styles.tableBodyCell}>
                    {bookingForAdmin.labName}
                  </td>
                  <td className={styles.tableBodyCell}>
                    {bookingForAdmin.ownerUsername}
                  </td>
                  <td className={styles.tableBodyCell}>
                    {bookingForAdmin.purpose}
                  </td>
                  <td className={styles.tableBodyCell}>
                    {bookingForAdmin.accessNote}
                  </td>
                  <td className={styles.tableBodyCell}>
                    {getBookingStatusLabel(bookingForAdmin.status)}
                  </td>
                  <td className={styles.tableBodyCell}>{bookingForAdmin.id}</td>
                  <td className={styles.tableBodyCell}>
                    {formatDateTime(bookingForAdmin.createdAt)}
                  </td>
                </tr>
              ))
            : body.map((exp) => (
                <tr key={exp.id} className={styles.tableBodyRow}>
                  <td className={styles.tableBodyCell}>{exp.title}</td>
                  <td className={styles.tableBodyCell}>{exp.labName}</td>
                  <td className={styles.tableBodyCell}>
                    {getExperimentStatusLabel(exp.status)}
                  </td>
                  <td className={styles.tableBodyCell}>
                    {getVisibilityStatus(exp.visibility)}
                  </td>
                  <td className={styles.tableBodyCell}>{exp.ownerUsername}</td>
                  <td className={styles.tableBodyCell}>{exp.sampleCount}</td>
                  <td className={styles.tableBodyCell}>
                    {formatDateTime(exp.updatedAt)}
                  </td>
                </tr>
              ))}
      </tbody>
    </table>
  );
};

export default Table;
