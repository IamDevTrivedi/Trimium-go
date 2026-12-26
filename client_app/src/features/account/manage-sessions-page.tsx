"use client";

import { ArrowLeftIcon, CloudOffIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { useGetSessionsQuery } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { cn } from "@/lib/utils";
import { ActiveSessionsSection } from "./active-sessions-section";
import { ManageSessionsPageSkeleton } from "./manage-sessions-page-skeleton";
import {
  buildManageSessionsHref,
  type SessionPageSize,
} from "./manage-sessions-query";
import { PreviousSessionsSection } from "./previous-sessions-section";
import { ACCOUNT_ROUTE } from "./routes";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

function ManageSessionsHeading() {
  return (
    <div className="flex flex-col items-start gap-3">
      <Link
        href={ACCOUNT_ROUTE}
        className={cn(
          buttonVariants({ variant: "ghost", size: "sm" }),
          "-ml-1.5",
        )}
      >
        <ArrowLeftIcon data-icon="inline-start" aria-hidden="true" />
        Back to account
      </Link>
      <div className="flex flex-col gap-1">
        <h1 className="font-heading text-2xl font-medium">Manage sessions</h1>
        <p className="text-muted-foreground">
          See each device and when it was last active, and sign out the ones you
          don&apos;t recognise.
        </p>
      </div>
    </div>
  );
}

export function ManageSessionsPage({
  page,
  limit,
}: {
  page: number;
  limit: SessionPageSize;
}) {
  const router = useRouter();
  const { data, currentData, isError, error, isFetching, refetch } =
    useGetSessionsQuery({ page, limit }, { refetchOnMountOrArgChange: true });

  useEffect(() => {
    if (
      currentData &&
      page > 1 &&
      currentData.active_sessions.length === 0 &&
      currentData.pagination.has_prev_page
    ) {
      router.replace(
        buildManageSessionsHref(
          Math.max(1, Math.min(page - 1, currentData.pagination.total_pages)),
          limit,
        ),
      );
    }
  }, [currentData, limit, page, router]);

  if (isError) {
    return (
      <div className="flex flex-col gap-6">
        <ManageSessionsHeading />
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <CloudOffIcon aria-hidden="true" />
                </EmptyMedia>
                <EmptyTitle>Couldn&apos;t load your sessions</EmptyTitle>
                <EmptyDescription>
                  {formatErrorMessage(toApiError(error))}
                </EmptyDescription>
              </EmptyHeader>
              <EmptyContent>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => void refetch()}
                >
                  Try again
                </Button>
              </EmptyContent>
            </Empty>
          </CardContent>
        </Card>
      </div>
    );
  }

  if (!data) {
    return <ManageSessionsPageSkeleton />;
  }

  return (
    <div className="flex flex-col gap-6">
      <ManageSessionsHeading />
      <ActiveSessionsSection
        sessions={data.active_sessions}
        pagination={data.pagination}
        page={data.pagination.page}
        limit={limit}
        isFetching={isFetching}
      />
      <PreviousSessionsSection sessions={data.previous_sessions} />
    </div>
  );
}
