"use client";

import {
  ArrowUpRightIcon,
  LayoutGridIcon,
  LogOutIcon,
  type LucideIcon,
  MonitorSmartphoneIcon,
  MoonStarIcon,
  ShieldCheckIcon,
  SunIcon,
  UserIcon,
} from "lucide-react";
import { useRouter } from "next/navigation";
import { useTheme } from "next-themes";
import {
  Command,
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from "@/components/ui/command";
import { useSignOutMutation } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast } from "@/lib/toast";
import { APP_NAVIGATION_ITEMS } from "./navigation";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const COULD_NOT_SIGN_OUT_TITLE = "Couldn't sign out";

const GO_TO_ITEMS = APP_NAVIGATION_ITEMS.filter(
  (item) => item.group === "go-to",
);
const EXTERNAL_ITEMS = APP_NAVIGATION_ITEMS.filter(
  (item) => item.group === "external",
);

const GO_TO_ICONS: Partial<Record<string, LucideIcon>> = {
  workspaces: LayoutGridIcon,
  account: UserIcon,
  "manage-sessions": MonitorSmartphoneIcon,
  "manage-mfa": ShieldCheckIcon,
};

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

export function CommandMenu({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const router = useRouter();
  const { resolvedTheme, setTheme } = useTheme();
  const [signOut, { isLoading: isSigningOut }] = useSignOutMutation();

  const isDark = resolvedTheme === "dark";
  const nextTheme = isDark ? "light" : "dark";
  const themeLabel = isDark ? "Change theme to light" : "Change theme to dark";
  const ThemeIcon = isDark ? SunIcon : MoonStarIcon;

  function handleNavigate(href: string) {
    onOpenChange(false);
    router.push(href);
  }

  function handleToggleTheme() {
    onOpenChange(false);
    setTheme(nextTheme);
  }

  function handleExternal(href: string) {
    onOpenChange(false);
    window.location.assign(href);
  }

  async function handleSignOut() {
    onOpenChange(false);
    try {
      await signOut().unwrap();
      toast.success({
        title: "Signed out",
        description:
          "This device was signed out. Your other devices stay signed in.",
      });
    } catch (error) {
      toast.error({
        title: COULD_NOT_SIGN_OUT_TITLE,
        description: formatErrorMessage(toApiError(error)),
      });
    }
  }

  return (
    <CommandDialog
      open={open}
      onOpenChange={onOpenChange}
      title="Go to"
      description="Search pages and actions"
    >
      <Command>
        <CommandInput placeholder="Search pages and actions…" />
        <CommandList className="max-h-96">
          <CommandEmpty>No matches.</CommandEmpty>
          <CommandGroup heading="Go to">
            {GO_TO_ITEMS.map((item) => {
              const Icon = GO_TO_ICONS[item.id];
              return (
                <CommandItem
                  key={item.id}
                  value={item.label}
                  onSelect={() => handleNavigate(item.href)}
                >
                  {Icon ? <Icon aria-hidden="true" /> : null}
                  {item.label}
                </CommandItem>
              );
            })}
          </CommandGroup>
          <CommandSeparator />
          <CommandGroup heading="Account">
            <CommandItem
              value="Sign out"
              disabled={isSigningOut}
              onSelect={() => void handleSignOut()}
            >
              <LogOutIcon aria-hidden="true" />
              Sign out
            </CommandItem>
          </CommandGroup>
          <CommandSeparator />
          <CommandGroup heading="Appearance">
            <CommandItem
              value={themeLabel}
              keywords={["theme", "mode", "toggle", "appearance", nextTheme]}
              onSelect={handleToggleTheme}
            >
              <ThemeIcon aria-hidden="true" />
              {themeLabel}
            </CommandItem>
          </CommandGroup>
          <CommandSeparator />
          <CommandGroup heading="Trimium">
            {EXTERNAL_ITEMS.map((item) => (
              <CommandItem
                key={item.id}
                value={item.label}
                onSelect={() => handleExternal(item.href)}
              >
                {item.label}
                <ArrowUpRightIcon
                  data-icon="inline-end"
                  className="ml-auto"
                  aria-hidden="true"
                />
              </CommandItem>
            ))}
          </CommandGroup>
        </CommandList>
      </Command>
    </CommandDialog>
  );
}
