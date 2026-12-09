import { useMutation, useQueryClient } from "@tanstack/react-query";
import { remindersApi } from "./api";
import type { Reminder } from "./types";
import { toast } from "@/store/toastStore";

export const useCreateReminder = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (data: Reminder) => remindersApi.setReminder(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["notifications"] });
      toast.success("Reminder is successfully set");
    },
    onError: () => {
      toast.error(`Couldn't set the reminder`);
    },
  });
};
