import { useMutation, useQueryClient } from "@tanstack/react-query";
import { labApi } from "./api";
import type { Lab } from "./types";
import { toast } from "@/store/toastStore";
import { labKeys } from "./queries";

export const useCreateLabAdmin = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (lab: Lab) => labApi.createLabAdmin(lab),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: labKeys.getLabs() });
      toast.success("Successfully created the lab");
    },
    onError: () => toast.error(`Couldn't create the lab`),
  });
};
