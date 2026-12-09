import { useMutation, useQueryClient } from "@tanstack/react-query";
import { notificationsApi } from "./api";
import { notificationsKeys } from "./queries";
import { toast } from "@/store/toastStore";

export const useNotificationRead = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (notificationId: string) =>
      notificationsApi.setNotificationRead(notificationId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: notificationsKeys.all });
      toast.success(`Notification marked as 'read'`);
    },
    onError: () => {
      toast.error(`Coludn't mark the notification`);
    },
  });
};
