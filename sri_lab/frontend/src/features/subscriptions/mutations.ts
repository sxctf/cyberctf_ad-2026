import { useMutation, useQueryClient } from "@tanstack/react-query";
import { subscriptionsApi } from "./api";
import { subscriptionsKeys } from "./queries";
import type { SubscriptionPayload } from "./types";
import { toast } from "@/store/toastStore";

export const useSubscribe = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (payload: SubscriptionPayload) =>
      subscriptionsApi.setSubscription(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: subscriptionsKeys.all });
      toast.success("Successfull subscription");
    },
    onError: () => {
      toast.error(`Couldn't sign up for a subscription`);
    },
  });
};

export const useDeleteSubscription = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => subscriptionsApi.deleteSubscription(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: subscriptionsKeys.all });
      toast.success("Successful unsubscribe");
    },
    onError: () => {
      toast.error(`Couldn't delete the subscription`);
    },
  });
};
