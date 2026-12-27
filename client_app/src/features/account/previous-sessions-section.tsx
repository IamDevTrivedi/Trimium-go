"use client";

import { HistoryIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Separator } from "@/components/ui/separator";
import type { Session } from "@/features/auth/types";
import { formatDateTime } from "@/lib/date";
import {
  formatSessionLocation,
  formatSessionRelativeTime,
} from "./session-display";

const REVOKED_REASON_LABELS: Record<string, string> = {
  logout: "Signed out",
  user_revoked: "Signed out remotely",
  password_change: "Password changed",
  reuse_detected: "Security sign-out",
  evicted: "Replaced by a newer sign-in",
};

function getReasonLabel(reason: string | null): string {
  if (reason === null) {
    return "Expired";
  }
  return REVOKED_REASON_LABELS[reason] ?? "Ended";
}

export function PreviousSessionsSection({ sessions }: { sessions: Session[] }) {
  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle>Previous sessions</CardTitle>
        <CardDescription>
          Sessions that ended recently, and why.
        </CardDescription>
      </CardHeader>
      <Separator />
      <CardContent>
        {sessions.length === 0 ? (
          <Empty>
            <EmptyHeader>
              <EmptyMedia variant="icon">
                <HistoryIcon aria-hidden="true" />
              </EmptyMedia>
              <EmptyTitle>No previous sessions</EmptyTitle>
              <EmptyDescription>
                Sessions that end will show up here.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <ItemGroup className="gap-6">
            {sessions.map((session) => (
              <Item key={session.id} role="listitem">
                <ItemMedia variant="icon">
                  <HistoryIcon aria-hidden="true" />
                </ItemMedia>
                <ItemContent className="min-w-0 gap-2">
                  <ItemTitle className="flex-wrap">
                    {session.useragent}
                    <Badge variant="outline">
                      {getReasonLabel(session.revoked_reason)}
                    </Badge>
                  </ItemTitle>
                  <ItemDescription className="line-clamp-none">
                    {formatSessionLocation(session)}
                  </ItemDescription>
                  <dl className="grid grid-cols-2 gap-x-6 gap-y-2.5 pt-1 sm:flex sm:flex-wrap sm:gap-x-8">
                    <div className="flex flex-col gap-0.5">
                      <dt className="text-xs text-muted-foreground">
                        Signed in
                      </dt>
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
                      <dt className="text-xs text-muted-foreground">Ended</dt>
                      <dd className="text-sm text-foreground">
                        {formatDateTime(
                          session.revoked_at ?? session.abs_expiry,
                        )}
                      </dd>
                    </div>
                  </dl>
                </ItemContent>
              </Item>
            ))}
          </ItemGroup>
        )}
      </CardContent>
    </Card>
  );
}
