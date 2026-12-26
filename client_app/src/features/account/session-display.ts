import { format, formatDistanceToNow } from "date-fns";
import { enGB } from "date-fns/locale";
import type { Session } from "@/features/auth/types";

export function formatSessionDate(timestamp: number): string {
  return format(timestamp, "d MMM yyyy", { locale: enGB });
}

export function formatSessionLastActive(timestamp: number): string {
  const clamped = Math.min(timestamp, Date.now());
  return `Last active ${formatDistanceToNow(clamped, {
    addSuffix: true,
    locale: enGB,
  })}`;
}

export function formatSessionLocation(session: Session): string {
  return `${session.geolocation} · ${session.ip}`;
}
