import { config } from "@/config/env";
import {
  ACCOUNT_ROUTE,
  MANAGE_MFA_ROUTE,
  MANAGE_SESSIONS_ROUTE,
} from "@/features/account/routes";
import { WORKSPACES_ROUTE } from "@/features/auth/sign-in/routes";

export type NavigationItemGroup = "go-to" | "account" | "external";

export type NavigationItem = {
  id: string;
  label: string;
  href: string;
  group: NavigationItemGroup;
};

export const APP_NAVIGATION_ITEMS: readonly NavigationItem[] = [
  {
    id: "workspaces",
    label: "Workspaces",
    href: WORKSPACES_ROUTE,
    group: "go-to",
  },
  {
    id: "account",
    label: "Account",
    href: ACCOUNT_ROUTE,
    group: "go-to",
  },
  {
    id: "manage-sessions",
    label: "Manage sessions",
    href: MANAGE_SESSIONS_ROUTE,
    group: "go-to",
  },
  {
    id: "manage-mfa",
    label: "Two-factor authentication",
    href: MANAGE_MFA_ROUTE,
    group: "go-to",
  },
  {
    id: "visit-website",
    label: "Visit the website",
    href: config.frontendLanderUrl,
    group: "external",
  },
];

const AUTH_ENTRY_PREFIXES = [
  "/signin",
  "/signup",
  "/reset-password",
  "/mfa",
  "/signout",
] as const;

export function isSafeNextPath(
  value: string | null | undefined,
): value is string {
  if (
    !value ||
    value !== value.trim() ||
    !value.startsWith("/") ||
    value.startsWith("//")
  ) {
    return false;
  }

  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i);
    if (code <= 0x1f || code === 0x7f || code === 0x5c) {
      return false;
    }
  }

  try {
    const baseOrigin =
      typeof window === "undefined"
        ? "http://localhost"
        : window.location.origin;
    const parsed = new URL(value, baseOrigin);
    if (parsed.origin !== baseOrigin || parsed.pathname === "/") {
      return false;
    }

    return !AUTH_ENTRY_PREFIXES.some(
      (prefix) =>
        parsed.pathname === prefix || parsed.pathname.startsWith(`${prefix}/`),
    );
  } catch {
    return false;
  }
}

export function resolveNextPath(value: string | null | undefined): string {
  return isSafeNextPath(value) ? value : WORKSPACES_ROUTE;
}
