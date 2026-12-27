"use client";

import {
  AlertCircleIcon,
  LogOutIcon,
  MonitorSmartphoneIcon,
} from "lucide-react";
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
import {
  useSignOutOthersMutation,
  useSignOutSessionMutation,
} from "@/features/auth/api";
import type { Session, SessionsPagination } from "@/features/auth/types";
import { type ApiError, toApiError } from "@/lib/api/response";
import { formatDateTime } from "@/lib/date";
import { toast } from "@/lib/toast";
import { ActiveSessionsPagination } from "./active-sessions-pagination";
import type { SessionPageSize } from "./manage-sessions-query";
import {
  formatSessionLocation,
  formatSessionRelativeTime,
} from "./session-display";

type ActiveSessionsSectionProps = {
  sessions: Session[];
  pagination: SessionsPagination;
  page: number;
  limit: SessionPageSize;
  isFetching: boolean;
};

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

export function ActiveSessionsSection({
  sessions,
  pagination,
  page,
  limit,
  isFetching,
}: ActiveSessionsSectionProps) {
  const [formError, setFormError] = useState<{
    message: string;
    page: number;
    limit: SessionPageSize;
  } | null>(null);
  const [signingOutSessionId, setSigningOutSessionId] = useState<string | null>(
    null,
  );
  const [signOutSession] = useSignOutSessionMutation();
  const [signOutOthers, { isLoading: isSigningOutOthers }] =
    useSignOutOthersMutation();

  const isActionLocked =
    signingOutSessionId !== null || isSigningOutOthers || isFetching;
  const hasOtherSessions =
    pagination.total_items > 1 || sessions.some((session) => !session.current);
  const visibleFormError =
    formError !== null && formError.page === page && formError.limit === limit
      ? formError.message
      : null;

  async function handleSignOut(session: Session) {
    setFormError(null);
    setSigningOutSessionId(session.id);
    try {
      await signOutSession({ session_id: session.id }).unwrap();
      toast.success({
        title: "Signed out",
        description: `${session.useragent} was signed out.`,
      });
    } catch (error) {
      const message = formatErrorMessage(toApiError(error));
      setFormError({ message, page, limit });
      toast.error({
        title: COULD_NOT_SIGN_OUT_TITLE,
        description: message,
      });
    } finally {
      setSigningOutSessionId(null);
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
      const message = formatErrorMessage(toApiError(error));
      setFormError({ message, page, limit });
      toast.error({
        title: COULD_NOT_SIGN_OUT_OTHERS_TITLE,
        description: message,
      });
    }
  }

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          Active sessions
          <Badge variant="secondary">{pagination.total_items} active</Badge>
        </CardTitle>
        <CardDescription>
          Signed in right now, most recently used first.
        </CardDescription>
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <ItemGroup className="gap-6">
          {sessions.map((session) => (
            <Item key={session.id} role="listitem">
              <ItemMedia variant="icon">
                <MonitorSmartphoneIcon aria-hidden="true" />
              </ItemMedia>
              <ItemContent className="min-w-0 gap-2">
                <ItemTitle className="flex-wrap">
                  {session.useragent}
                  {session.current ? (
                    <Badge variant="secondary">This device</Badge>
                  ) : null}
                </ItemTitle>
                <ItemDescription className="line-clamp-none">
                  {formatSessionLocation(session)}
                </ItemDescription>
                <dl className="grid grid-cols-2 gap-x-6 gap-y-2.5 pt-1 sm:flex sm:flex-wrap sm:gap-x-8">
                  <div className="flex flex-col gap-0.5">
                    <dt className="text-xs text-muted-foreground">Signed in</dt>
                    <dd className="text-sm text-foreground">
                      {formatDateTime(session.created_at)}
                    </dd>
                  </div>
                  <div className="flex flex-col gap-0.5">
                    <dt className="text-xs text-muted-foreground">
                      Last active
                    </dt>
                    <dd className="text-sm text-foreground">
                      {formatSessionRelativeTime(session.last_active_at)}
                    </dd>
                  </div>
                  <div className="flex flex-col gap-0.5">
                    <dt className="text-xs text-muted-foreground">Ends</dt>
                    <dd className="text-sm text-foreground">
                      {formatDateTime(session.abs_expiry)}
                    </dd>
                  </div>
                </dl>
              </ItemContent>
              {!session.current ? (
                <ItemActions className="basis-full justify-end sm:basis-auto sm:justify-start">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={isActionLocked}
                    onClick={() => void handleSignOut(session)}
                  >
                    {signingOutSessionId === session.id ? (
                      <Spinner data-icon="inline-start" aria-hidden="true" />
                    ) : null}
                    Sign out
                  </Button>
                </ItemActions>
              ) : null}
            </Item>
          ))}
        </ItemGroup>
        {visibleFormError ? (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden="true" />
            <AlertDescription>{visibleFormError}</AlertDescription>
          </Alert>
        ) : null}
        {pagination.total_pages > 1 ? (
          <>
            <Separator />
            <ActiveSessionsPagination
              pagination={pagination}
              page={page}
              limit={limit}
            />
          </>
        ) : null}
        {hasOtherSessions ? (
          <>
            <Separator />
            <Item>
              <ItemMedia variant="icon">
                <LogOutIcon aria-hidden="true" />
              </ItemMedia>
              <ItemContent className="min-w-0 gap-1">
                <ItemTitle>Sign out of all other devices</ItemTitle>
                <ItemDescription className="line-clamp-none">
                  Every other device is signed out now and has to sign in again.
                  This device stays signed in.
                </ItemDescription>
              </ItemContent>
              <ItemActions className="basis-full justify-end sm:basis-auto sm:justify-start">
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  disabled={isActionLocked}
                  onClick={() => void handleSignOutOthers()}
                >
                  {isSigningOutOthers ? (
                    <Spinner data-icon="inline-start" aria-hidden="true" />
                  ) : null}
                  Sign out all
                </Button>
              </ItemActions>
            </Item>
          </>
        ) : null}
      </CardContent>
    </Card>
  );
}
