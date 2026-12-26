import { MANAGE_SESSIONS_ROUTE } from "./routes";

export const SESSIONS_PAGE_SIZES = [10, 25, 50] as const;

export type SessionPageSize = (typeof SESSIONS_PAGE_SIZES)[number];

export const DEFAULT_SESSIONS_PAGE = 1;
export const DEFAULT_SESSIONS_PAGE_SIZE: SessionPageSize = 10;

function firstParam(raw: string | string[] | undefined): string | undefined {
  return typeof raw === "string" ? raw : raw?.[0];
}

export function toSessionPageSize(
  raw: string | string[] | undefined,
): SessionPageSize | undefined {
  const value = firstParam(raw);
  if (value === undefined) {
    return undefined;
  }
  return SESSIONS_PAGE_SIZES.find((size) => String(size) === value);
}

function parsePositivePage(raw: string | string[] | undefined): number {
  const value = firstParam(raw);
  if (value === undefined || !/^\d+$/.test(value)) {
    return DEFAULT_SESSIONS_PAGE;
  }
  const parsed = Number.parseInt(value, 10);
  return Number.isSafeInteger(parsed) && parsed >= 1
    ? parsed
    : DEFAULT_SESSIONS_PAGE;
}

export function parseManageSessionsQuery(query: {
  page?: string | string[];
  limit?: string | string[];
}): { page: number; limit: SessionPageSize } {
  return {
    page: parsePositivePage(query.page),
    limit: toSessionPageSize(query.limit) ?? DEFAULT_SESSIONS_PAGE_SIZE,
  };
}

export function buildManageSessionsHref(
  page: number,
  limit: SessionPageSize,
): string {
  return `${MANAGE_SESSIONS_ROUTE}?page=${page}&limit=${limit}`;
}
