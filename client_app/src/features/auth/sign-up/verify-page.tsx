"use client";

import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { AuthCard } from "@/components/auth-card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useSignUpVerifyQuery } from "@/features/auth/api";
import { toApiError } from "@/lib/api/response";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";

export function SignUpVerifyPage({ cid }: { cid: string }) {
  const router = useRouter();
  const { isLoading, isFetching, isSuccess, isError, error, refetch } =
    useSignUpVerifyQuery({ cid }, { skip: cid === "" });

  useEffect(() => {
    if (isSuccess && cid !== "") {
      router.replace(`/signup/create?cid=${encodeURIComponent(cid)}`);
    }
  }, [cid, isSuccess, router]);

  if (cid === "") {
    return (
      <AuthCard
        title="Verification link incomplete"
        description="The link you opened is missing its verification code. Request a new email and open the fresh link."
        footer="Request a fresh link to continue."
      >
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href="/signup/init" />}
        >
          Request a new email
        </Button>
      </AuthCard>
    );
  }

  if (isLoading || isFetching || isSuccess || !isError) {
    return (
      <AuthCard
        title="Verifying your email"
        footer="Keep this tab open while we verify your email."
      >
        <div className="flex flex-col items-center gap-3 py-4 text-center">
          <Spinner className="size-6" />
          <p className="text-sm text-muted-foreground">Give us a moment</p>
        </div>
      </AuthCard>
    );
  }

  const apiError = toApiError(error);
  const errorMessage =
    apiError.status !== null && apiError.status >= 500
      ? SERVER_ERROR_MESSAGE
      : apiError.message;

  return (
    <AuthCard
      title="Couldn't verify your email"
      footer="Open the link in the same browser and network you used to sign up."
    >
      <Alert variant="destructive">
        <AlertCircleIcon aria-hidden="true" />
        <AlertDescription>{errorMessage}</AlertDescription>
      </Alert>
      <div className="flex flex-col gap-3">
        <Button
          type="button"
          size="lg"
          className="w-full"
          onClick={() => void refetch()}
        >
          Try again
        </Button>
        <Button
          variant="outline"
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href="/signup/init" />}
        >
          Request a new email
        </Button>
      </div>
    </AuthCard>
  );
}
