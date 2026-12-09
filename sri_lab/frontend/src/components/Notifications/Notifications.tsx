import styles from "./Notifications.module.css";
import LabelInput from "@components/SharedComponents/LabelInput";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { MoveUp } from "lucide-react";
import { useNotifications } from "@features/notifications/queries";
import { useNotificationRead } from "@features/notifications/mutations";
import { useLabs } from "@features/laboratories/queries";
import { useSubscribe } from "@features/subscriptions/mutations";
import { useSubscriptions } from "@features/subscriptions/queries";
import { useCreateReminder } from "@features/reminders/mutations";
import { useDeleteSubscription } from "@features/subscriptions/mutations";
import { formatDateTime } from "@utils/utils";
import { toast } from "@store/toastStore";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import LabelSelect from "@components/SharedComponents/LabelSelect";
import HeaderText from "@components/SharedComponents/HeaderText";
import Loader from "@components/SharedComponents/Loader";
import ErrorMessage from "@components/SharedComponents/ErrorMessage";
import InfoMessage from "@components/SharedComponents/InfoMessage";

type NotificationType = "all" | "unread";

const conformity: Record<string, string> = {
  NOTIFICATION_KIND_UNSPECIFIED: "UNSPECIFIED ",
  NOTIFICATION_KIND_SYSTEM: "SYSTEM ",
  NOTIFICATION_KIND_BOOKING: "BOOKING ",
  NOTIFICATION_KIND_EXPERIMENT: "EXPERIMENT ",
  NOTIFICATION_KIND_REMINDER: "REMINDER ",
};

const getFirstTwoWords = (str: string): string => {
  return str
    .replace(/[^\w\s]/g, "")
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .join(" ");
};

const Notifications = () => {
  const navigate = useNavigate();

  const markRead = useNotificationRead();
  const createReminder = useCreateReminder();
  const deleteSubscription = useDeleteSubscription();

  const { notifications, isLoading, isError, error } = useNotifications();
  const unreadNotifications = notifications.filter(
    (notification) => notification.read === false,
  );
  const { labs } = useLabs();
  const labOptions = labs.map((lab) => {
    return {
      id: lab.id,
      name: lab.name,
    };
  });
  const { subscriptions } = useSubscriptions();
  const subscribeToLab = useSubscribe();

  const [notificationFilter, setNotificationFilter] =
    useState<NotificationType>("all");
  const [title, setTitle] = useState<string>("");
  const [body, setBody] = useState<string>("");
  const [remindAt, setRemindAt] = useState<string>("");
  const [selectedLab, setSelectedLab] = useState<string>("");

  const handleSubscribe = () => {
    if (!selectedLab) {
      toast.error("Choose a lab to subscribe");
      return;
    }

    const topic = `lab:${selectedLab}`;

    const alreadySubscribed = subscriptions.some((sub) => sub.topic === topic);

    if (alreadySubscribed) {
      toast.error("You are already subscribed to this laboratory");
      return;
    }

    if (subscribeToLab.isPending) return;
    subscribeToLab.mutate({ topic });
  };

  const handleUnsubscribe = (subscriptionId: string) => {
    if (
      deleteSubscription.isPending &&
      deleteSubscription.variables === subscriptionId
    )
      return;
    deleteSubscription.mutate(subscriptionId);
  };

  const handleNotificationRead = (id: string) => {
    if (markRead.isPending && markRead.variables === id) return;
    markRead.mutate(id);
  };

  const createNewReminder = () => {
    if (!title || !body || !remindAt) {
      toast.error("Fill all the fields");
      return;
    }

    createReminder.mutate({
      title,
      body,
      remindAt: new Date(remindAt).toISOString(),
    });
  };

  return (
    <div className={styles.notificationsContainer}>
      <header className={styles.notificationsHeaderContainer}>
        <HeaderText
          text="Notifications"
          subText="System messages, booking and experiment events, personal reminders"
        />
      </header>
      <div className={styles.notificationsPanel}>
        <section className={styles.currentNotifications}>
          <div className={styles.currentNotificationsHeader}>
            <span
              className={`${styles.notificationFilterOption} ${notificationFilter === "all" ? styles.activeFilterOption : ""}`}
              onClick={() => setNotificationFilter("all")}
            >
              <span>
                All{" "}
                <span className={styles.notificationFilterOptionText}>
                  {notifications.length}
                </span>
              </span>
            </span>
            <span
              className={`${styles.notificationFilterOption} ${notificationFilter === "unread" ? styles.activeFilterOption : ""}`}
              onClick={() => setNotificationFilter("unread")}
            >
              <span>
                Unread{" "}
                <span className={styles.notificationFilterOptionText}>
                  {unreadNotifications.length}
                </span>
              </span>
            </span>
          </div>

          {isLoading && <Loader size={16} />}

          {isError && (
            <ErrorMessage
              text={`Failed to load notifications: ${error?.message}`}
            />
          )}

          {!isLoading && !isError && (
            <>
              {notifications.length === 0 && (
                <InfoMessage text="No notifications yet" />
              )}

              {notificationFilter === "all" &&
                notifications.map((item) => (
                  <div key={item.id} className={styles.reminderContainer}>
                    <div
                      className={`${styles.readIndicator} ${item.read === false ? styles.readIndicatorVisible : ""}`}
                    ></div>
                    <div className={styles.innerContainer}>
                      <div className={styles.firstLineText}>
                        <p className={styles.itemKind}>
                          {conformity[item.kind]}
                        </p>
                        <p className={styles.itemCreatedAt}>
                          {formatDateTime(item.createdAt).toUpperCase()}
                        </p>
                      </div>
                      <span className={styles.innerContainerTitle}>
                        {getFirstTwoWords(item.title)}
                      </span>
                      <span className={styles.itemLastString}>
                        {getFirstTwoWords(item.body)}
                      </span>
                      {item.remindAt && (
                        <span className={styles.reminderText}>
                          Remind at: {formatDateTime(item.remindAt)}
                        </span>
                      )}
                    </div>
                    {item.read === false && (
                      <TransparentButton
                        buttonText="Mark as read"
                        onClickFunction={() => handleNotificationRead(item.id)}
                        isLoading={
                          markRead.isPending && markRead.variables === item.id
                        }
                      />
                    )}
                  </div>
                ))}

              {notificationFilter === "unread" &&
                notifications
                  .filter((item) => item.read === false)
                  .map((item) => (
                    <div key={item.id} className={styles.reminderContainer}>
                      <div
                        className={`${styles.readIndicator} ${item.read === false ? styles.readIndicatorVisible : ""}`}
                      ></div>

                      <div className={styles.innerContainer}>
                        <div className={styles.firstLineText}>
                          {" "}
                          <span className={styles.itemKind}>
                            {conformity[item.kind]}
                            {item.kind === "SYSTEM" && <span>{item.id}</span>}
                          </span>
                          <span className={styles.itemCreatedAt}>
                            {formatDateTime(item.createdAt).toUpperCase()}
                          </span>
                        </div>
                        <span className={styles.innerContainerTitle}>
                          {getFirstTwoWords(item.title)}
                        </span>
                        <span>{item.topic}</span>
                        {item.remindAt && (
                          <span className={styles.reminderText}>
                            Remind at: {item.remindAt}
                          </span>
                        )}
                      </div>
                      {item.read === false && (
                        <button
                          type="button"
                          onClick={() => handleNotificationRead(item.id)}
                          className={styles.markReadButton}
                        >
                          Mark as read
                        </button>
                      )}
                    </div>
                  ))}
            </>
          )}
        </section>
        <section className={styles.newNotifications}>
          <h2 className={styles.newNotificationsHeader}>New reminder</h2>
          <p className={styles.notificationsDescription}>Visible only to you</p>

          <LabelInput upperText="Title" value={title} setValue={setTitle} />
          <LabelInput
            upperText="Text"
            isTextarea={true}
            value={body}
            setValue={setBody}
          />

          <LabelInput
            upperText="When to remind"
            type="date"
            value={remindAt}
            setValue={setRemindAt}
          />
          <button
            type="button"
            onClick={createNewReminder}
            disabled={createReminder.isPending}
            className={styles.submitButton}
          >
            <p className={styles.buttonText}>
              {createReminder.isPending ? "Creating..." : "Create reminder"}
            </p>
            <MoveUp className={styles.buttonArrow} />
          </button>

          <section className={styles.labSubscriptionPanel}>
            <div className={styles.firstBlock}>
              <h2 className={styles.labSmalHeader}>Laboratory subscriptions</h2>
              <p className={styles.notificationsDescription}>
                Notifications regarding bookings and announcements for selected
                laboratories
              </p>
            </div>
            {subscriptions.map((sub) => (
              <div className={styles.subContainer} key={sub.id}>
                <div>
                  <p
                    className={styles.subLabName}
                    onClick={() =>
                      navigate(`/laboratories/${sub.topic.slice(4)}`)
                    }
                  >
                    {sub.labName}
                  </p>
                  <p className={styles.subTopic}>{sub.topic}</p>
                </div>

                <TransparentButton
                  buttonText="Unsubscribe"
                  onClickFunction={() => handleUnsubscribe(sub.id)}
                  isLoading={
                    deleteSubscription.isPending &&
                    deleteSubscription.variables === sub.id
                  }
                />
              </div>
            ))}
            <div className={styles.buttonsContainer}>
              <LabelSelect
                upperText="Add subscription"
                variant="objects"
                options={labOptions}
                value={selectedLab}
                setValue={setSelectedLab}
              />
              <TransparentButton
                buttonText="Subscribe"
                onClickFunction={handleSubscribe}
                isLoading={subscribeToLab.isPending}
                disabled={subscribeToLab.isPending}
              />
            </div>
          </section>
        </section>
      </div>
    </div>
  );
};

export default Notifications;
