import { useMutation, useQueryClient } from "@tanstack/react-query";
import { bookingsApi } from "./api";
import { bookingsKeys } from "./queries";
import type { BookingData } from "./types";
import { labKeys } from "../laboratories/queries";
import { toast } from "@/store/toastStore";

export const useCreateBooking = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (data: BookingData) => bookingsApi.createBooking(data),
    onSuccess: (variables) => {
      qc.invalidateQueries({ queryKey: bookingsKeys.getBookings() });
      qc.invalidateQueries({
        queryKey: labKeys.getLabSchedule(variables.labId),
      });
      toast.success("Successfully created the boooking");
    },
    onError: () => {
      toast.error(`Couldn't create the booking`);
    },
  });
};

export const useCancelBooking = () => {
  const qc = useQueryClient();

  return useMutation({
    mutationFn: (bookingId: string) => bookingsApi.cancelBooking(bookingId),
    onSuccess: (_data, bookingId) => {
      qc.invalidateQueries({ queryKey: bookingsKeys.getBookings() });
      qc.invalidateQueries({ queryKey: bookingsKeys.getBooking(bookingId) });
      toast.success("Successfully canceled the booking");
    },
    onError: () => {
      toast.error(`Couldn't cancel the booking`);
    },
  });
};
