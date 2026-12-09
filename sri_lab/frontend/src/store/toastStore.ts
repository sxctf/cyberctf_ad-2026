import { create } from "zustand";

export type ToastType = "error" | "success";

export type Toast = {
  id: string;
  type: ToastType;
  message: string;
};

type ToastState = {
  toasts: Toast[];
  addToast: (type: ToastType, message: string) => void;
  removeToast: (id: string) => void;
};

export const useToastStore = create<ToastState>((set) => ({
  toasts: [],

  addToast: (type: ToastType, message: string) => {
    const id = crypto.randomUUID();
    set((state) => ({
      toasts: [...state.toasts, { id, message, type }],
    }));

    setTimeout(() => {
      set((state) => ({
        toasts: state.toasts.filter((i) => i.id !== id),
      }));
    }, 4000);
  },

  removeToast: (id: string) => {
    set((state) => ({
      toasts: state.toasts.filter((i) => i.id !== id),
    }));
  },
}));

export const toast = {
  success: (message: string) =>
    useToastStore.getState().addToast("success", message),
  error: (message: string) =>
    useToastStore.getState().addToast("error", message),
};
