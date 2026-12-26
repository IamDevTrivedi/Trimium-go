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
const INCOMPLETE_LINK_TITLE = "This verification link is incomplete";
const INCOMPLETE_LINK_MESSAGE =
  "It's missing part of its address. Request a new verification link to continue.";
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
          title: INCOMPLETE_LINK_TITLE,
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
        title={INCOMPLETE_LINK_TITLE}
        description={INCOMPLETE_LINK_MESSAGE}
        footer="Open the full link in this browser on the same network you used to sign up."
      >
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href="/signup/init" />}
        >
          Request a new verification link
        </Button>
      </AuthCard>
    );
  }

  if (isLoading || isFetching || isSuccess || !isError) {
    return (
      <AuthCard
        title="Verifying your email"
        description="Give us a moment while we confirm your email address."
        footer="Keep this tab open until we're done."
      >
        <div className="flex flex-col items-center gap-3 py-4 text-center">
          <Spinner className="size-6" />
        </div>
      </AuthCard>
    );
  }

  const errorMessage = formatErrorMessage(toApiError(error));

  return (
    <AuthCard
      title="Couldn't verify your email"
      description="Something kept this link from working. Check the details below or request a new verification link."
      footer="Open the link in this browser on the same network you used to sign up."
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
          Request a new verification link
        </Button>
      </div>
    </AuthCard>
  );
}
