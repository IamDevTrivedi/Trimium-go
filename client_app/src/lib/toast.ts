import { sileo } from "sileo";
import { toApiError } from "@/lib/api/response";

export const toast = sileo;

export function toastApiError(
  error: unknown,
  title = "Something went wrong",
): void {
  toast.error({ title, description: toApiError(error).message });
}
