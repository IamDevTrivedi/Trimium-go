import { format } from "date-fns";
import { enGB } from "date-fns/locale";

export function formatDateTime(timestamp: number): string {
  return format(timestamp, "d MMM yyyy, HH:mm", { locale: enGB });
}
