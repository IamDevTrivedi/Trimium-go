"use client";

import { LogOutIcon, UserIcon } from "lucide-react";
import Link from "next/link";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { ACCOUNT_ROUTE } from "@/features/account/routes";
import { useSignOutMutation } from "@/features/auth/api";
import { useProfile } from "@/features/user/use-profile";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast } from "@/lib/toast";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const COULD_NOT_SIGN_OUT_TITLE = "Couldn't sign out";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

function getInitials(firstName: string, lastName: string): string {
  const first = Array.from(firstName.trim())[0] ?? "";
  const last = Array.from(lastName.trim())[0] ?? "";
  return `${first}${last}`.toUpperCase();
}

export function AccountMenu() {
  const { data: profile } = useProfile();
  const [signOut, { isLoading: isSigningOut }] = useSignOutMutation();

  const fullName = profile
    ? `${profile.first_name} ${profile.last_name}`.trim()
    : "";
  const initials = profile
    ? getInitials(profile.first_name, profile.last_name) || "?"
    : "?";

  async function handleSignOut() {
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
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="rounded-full"
            aria-label="Account menu"
          />
        }
      >
        <Avatar className="size-8">
          <AvatarImage
            src={profile?.profile_photo_url || undefined}
            alt={fullName ? `Profile photo of ${fullName}` : "Profile photo"}
          />
          <AvatarFallback>{initials}</AvatarFallback>
        </Avatar>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel>
            {profile ? (
              <div className="flex min-w-0 flex-col">
                <span className="truncate text-sm font-medium text-foreground">
                  {fullName || "Account"}
                </span>
                <span className="truncate text-xs font-normal text-muted-foreground">
                  {profile.email}
                </span>
              </div>
            ) : (
              "Account"
            )}
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem render={<Link href={ACCOUNT_ROUTE} />}>
            <UserIcon aria-hidden="true" />
            Account
          </DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            disabled={isSigningOut}
            onClick={() => void handleSignOut()}
          >
            <LogOutIcon aria-hidden="true" />
            Sign out
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
