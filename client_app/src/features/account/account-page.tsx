"use client";

import { CloudOffIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { AccountPageSkeleton } from "@/features/account/account-page-skeleton";
import { ChangePasswordSection } from "@/features/account/change-password-section";
import { ManageMfaSection } from "@/features/account/manage-mfa-section";
import { ManageSessionsSection } from "@/features/account/manage-sessions-section";
import { ProfileSection } from "@/features/account/profile-section";
import { useProfile } from "@/features/user/use-profile";
import { type ApiError, toApiError } from "@/lib/api/response";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";

function formatErrorMessage(apiError: ApiError): string {
  return apiError.status !== null && apiError.status >= 500
    ? SERVER_ERROR_MESSAGE
    : apiError.message;
}

export function AccountPage() {
  const { data: profile, isError, error, refetch } = useProfile();

  if (!profile) {
    if (!isError) {
      return <AccountPageSkeleton />;
    }

    return (
      <div className="flex flex-col gap-6">
        <div className="flex flex-col gap-1">
          <h1 className="font-heading text-2xl font-medium">Account</h1>
          <p className="text-muted-foreground">
            Your profile, password and sign-in security in one place.
          </p>
        </div>
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <CloudOffIcon aria-hidden="true" />
                </EmptyMedia>
                <EmptyTitle>Couldn&apos;t load your account</EmptyTitle>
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

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="font-heading text-2xl font-medium">Account</h1>
        <p className="text-muted-foreground">
          Your profile, password and sign-in security in one place.
        </p>
      </div>
      <ProfileSection profile={profile} />
      <ChangePasswordSection email={profile.email} />
      <ManageMfaSection />
      <ManageSessionsSection />
    </div>
  );
}
