"use client";

import {
  AlertCircleIcon,
  ChevronRightIcon,
  LogOutIcon,
  MonitorSmartphoneIcon,
} from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { MANAGE_SESSIONS_ROUTE } from "@/features/account/routes";
import {
  useGetSessionsQuery,
  useSignOutMutation,
  useSignOutOthersMutation,
} from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast } from "@/lib/toast";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const COULD_NOT_SIGN_OUT_TITLE = "Couldn't sign out";
const COULD_NOT_SIGN_OUT_OTHERS_TITLE = "Couldn't sign out other devices";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

function formatSignedOutOthers(count: number): string {
  if (count === 0) return "No other devices were signed in.";
  if (count === 1) return "1 device signed out. This device stays signed in.";
  return `${count} devices signed out. This device stays signed in.`;
}

export function ManageSessionsSection() {
  const { data: sessions } = useGetSessionsQuery(
    { page: 1, limit: 1 },
    { refetchOnMountOrArgChange: true },
  );
  const activeSessionCount = sessions?.pagination.total_items;

  const [formError, setFormError] = useState<string | null>(null);
  const [signOut, { isLoading: isSigningOut }] = useSignOutMutation();
  const [signOutOthers, { isLoading: isSigningOutOthers }] =
    useSignOutOthersMutation();

  const isPending = isSigningOut || isSigningOutOthers;

  function reportError(error: unknown, title: string) {
    const message = formatErrorMessage(toApiError(error));
    setFormError(message);
    toast.error({ title, description: message });
  }

  async function handleSignOut() {
    setFormError(null);
    try {
      await signOut().unwrap();
      toast.success({
        title: "Signed out",
        description:
          "This device was signed out. Your other devices stay signed in.",
      });
    } catch (error) {
      reportError(error, COULD_NOT_SIGN_OUT_TITLE);
    }
  }

  async function handleSignOutOthers() {
    setFormError(null);
    try {
      const { signed_out } = await signOutOthers().unwrap();
      toast.success({
        title: "Other devices signed out",
        description: formatSignedOutOthers(signed_out),
      });
    } catch (error) {
      reportError(error, COULD_NOT_SIGN_OUT_OTHERS_TITLE);
    }
  }

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle>Manage sessions</CardTitle>
        <CardDescription>
          Every device where you&apos;re signed in. You can have up to 5 at
          once; a 6th sign-in signs out the one that&apos;s been idle the
          longest.
        </CardDescription>
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <ItemGroup>
          {/* biome-ignore lint/a11y/useSemanticElements: ItemGroup renders a div[role=list], so li would be invalid HTML nesting */}
          <div role="listitem">
            <Item render={<Link href={MANAGE_SESSIONS_ROUTE} />}>
              <ItemMedia variant="icon">
                <MonitorSmartphoneIcon aria-hidden="true" />
              </ItemMedia>
              <ItemContent>
                <ItemTitle>
                  Manage sessions
                  {activeSessionCount !== undefined ? (
                    <Badge variant="secondary">
                      {activeSessionCount} active
                    </Badge>
                  ) : null}
                </ItemTitle>
                <ItemDescription className="line-clamp-none">
                  See each device and when it was last active, and sign out the
                  ones you don&apos;t recognise.
                </ItemDescription>
              </ItemContent>
              <ItemActions>
                <ChevronRightIcon
                  aria-hidden="true"
                  className="size-4 text-muted-foreground"
                />
              </ItemActions>
            </Item>
          </div>
          <Item role="listitem">
            <ItemMedia variant="icon">
              <LogOutIcon aria-hidden="true" />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>Sign out of this device</ItemTitle>
              <ItemDescription className="line-clamp-none">
                Only this device. Your other devices stay signed in.
              </ItemDescription>
            </ItemContent>
            <ItemActions>
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={isPending}
                onClick={() => void handleSignOut()}
              >
                {isSigningOut ? (
                  <Spinner data-icon="inline-start" aria-hidden="true" />
                ) : null}
                Sign out
              </Button>
            </ItemActions>
          </Item>
          <Item role="listitem">
            <ItemMedia variant="icon">
              <LogOutIcon aria-hidden="true" />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>Sign out of all other devices</ItemTitle>
              <ItemDescription className="line-clamp-none">
                Every other device is signed out now and has to sign in again.
                This device stays signed in.
              </ItemDescription>
            </ItemContent>
            <ItemActions>
              <Button
                type="button"
                variant="destructive"
                size="sm"
                disabled={isPending}
                onClick={() => void handleSignOutOthers()}
              >
                {isSigningOutOthers ? (
                  <Spinner data-icon="inline-start" aria-hidden="true" />
                ) : null}
                Sign out all
              </Button>
            </ItemActions>
          </Item>
        </ItemGroup>
        {formError ? (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden="true" />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        ) : null}
      </CardContent>
    </Card>
  );
}
