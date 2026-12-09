export type Notification = {
  id: string;
  kind: string;
  title: string;
  body: string;
  topic: string;
  read: boolean;
  createdAt: string;
  remindAt: string;
  labName: string;
  labId: string;
};

export type NotificationRespond = {};

export type Notifications = {
  notifications: Notification[];
  unreadCount: number;
};
