import { toast as baseToast } from "@/components/ui/toast";
import { toApiError } from "@/lib/api/response";

type ToastOptions = Omit<Parameters<typeof baseToast.add>[0], "type">;

export const toast = {
  add: baseToast.add,
  show: (options: ToastOptions) => baseToast.add(options),
  success: (options: ToastOptions) =>
    baseToast.add({ ...options, type: "success" }),
  error: (options: ToastOptions) =>
    baseToast.add({ ...options, type: "error" }),
  warning: (options: ToastOptions) =>
    baseToast.add({ ...options, type: "warning" }),
  info: (options: ToastOptions) => baseToast.add({ ...options, type: "info" }),
  loading: (options: ToastOptions) =>
    baseToast.add({ ...options, type: "loading" }),
  promise: baseToast.promise,
  update: baseToast.update,
  close: baseToast.close,
};

export function toastInvalidForm(): void {
  toast.error({
    title: "Check the highlighted fields",
    description: "Some details are missing or invalid.",
  });
}

export function toastApiError(
  error: unknown,
  title = "Something went wrong",
): void {
  toast.error({ title, description: toApiError(error).message });
}
