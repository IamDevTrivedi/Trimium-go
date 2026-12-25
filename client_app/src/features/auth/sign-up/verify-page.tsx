"use client";

import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef } from "react";
import { AuthCard } from "@/components/auth-card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useSignUpVerifyQuery } from "@/features/auth/api";
import {
  rememberVerifiedId,
  VERIFIED_ID_KEYS,
} from "@/features/auth/verified-id";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast } from "@/lib/toast";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INCOMPLETE_LINK_MESSAGE =
  "The link you opened is missing its verification code. Request a new email and open the fresh link.";
const COULD_NOT_VERIFY_TITLE = "Couldn't verify your email";

function formatErrorMessage(error: ApiError): string {
  if (error.status !== null && error.status >= 500) {
    return SERVER_ERROR_MESSAGE;
  }
  return error.message;
}

export function SignUpVerifyPage({ cid }: { cid: string }) {
  const router = useRouter();
  const lastNotifiedFailure = useRef<unknown>(null);
  const { isLoading, isFetching, isSuccess, isError, error, refetch } =
    useSignUpVerifyQuery({ cid }, { skip: cid === "" });

  useEffect(() => {
    if (isSuccess && cid !== "") {
      rememberVerifiedId(VERIFIED_ID_KEYS.signUpCreate, cid);
      toast.success({
        title: "Email verified",
        description: "Finish creating your account.",
      });
      router.replace(`/signup/create?cid=${encodeURIComponent(cid)}`);
    }
  }, [cid, isSuccess, router]);

  useEffect(() => {
    if (cid === "") {
      if (lastNotifiedFailure.current !== INCOMPLETE_LINK_MESSAGE) {
        lastNotifiedFailure.current = INCOMPLETE_LINK_MESSAGE;
        toast.error({
          title: COULD_NOT_VERIFY_TITLE,
          description: INCOMPLETE_LINK_MESSAGE,
        });
      }
      return;
    }
    if (error !== undefined && error !== lastNotifiedFailure.current) {
      lastNotifiedFailure.current = error;
      toast.error({
        title: COULD_NOT_VERIFY_TITLE,
        description: formatErrorMessage(toApiError(error)),
      });
    }
  }, [cid, error]);

  if (cid === "") {
    return (
      <AuthCard
        title="Verification link incomplete"
        description={INCOMPLETE_LINK_MESSAGE}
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

  const errorMessage = formatErrorMessage(toApiError(error));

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
