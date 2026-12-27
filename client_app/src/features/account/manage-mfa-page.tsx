"use client";

import { ArrowLeftIcon, CloudOffIcon } from "lucide-react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Separator } from "@/components/ui/separator";
import { useGetMfaStateQuery } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { cn } from "@/lib/utils";
import { ManageMfaPageSkeleton } from "./manage-mfa-page-skeleton";
import { MfaSetupSection } from "./mfa-setup-section";
import { MfaTurnOffSection } from "./mfa-turn-off-section";
import { ACCOUNT_ROUTE } from "./routes";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

function ManageMfaHeading() {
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
        <h1 className="font-heading text-2xl font-medium">
          Two-factor authentication
        </h1>
        <p className="text-muted-foreground">
          Ask for a code from your authenticator app at every sign-in.
        </p>
      </div>
    </div>
  );
}

export function ManageMfaPage() {
  const { data, isError, error, refetch } = useGetMfaStateQuery(undefined, {
    refetchOnMountOrArgChange: true,
  });

  if (isError) {
    return (
      <div className="flex flex-col gap-6">
        <ManageMfaHeading />
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <CloudOffIcon aria-hidden="true" />
                </EmptyMedia>
                <EmptyTitle>
                  Couldn&apos;t load your two-factor settings
                </EmptyTitle>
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
    return <ManageMfaPageSkeleton />;
  }

  const mfaEnabled = data.mfa_enabled;

  return (
    <div className="flex flex-col gap-6">
      <ManageMfaHeading />
      <Card className="w-full">
        <CardHeader>
          <CardTitle className="flex flex-wrap items-center gap-2">
            Two-factor authentication
            {mfaEnabled ? (
              <Badge variant="default">On</Badge>
            ) : (
              <Badge variant="outline">Off</Badge>
            )}
          </CardTitle>
          <CardDescription>
            {mfaEnabled
              ? "Every sign-in asks for your password and a code from your authenticator app."
              : "Your password alone protects your account."}
          </CardDescription>
        </CardHeader>
        <Separator />
        <CardContent>
          {mfaEnabled ? (
            <MfaTurnOffSection deviceName={data.device_name} />
          ) : (
            <MfaSetupSection />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
