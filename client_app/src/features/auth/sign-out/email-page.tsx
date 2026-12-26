"use client";

import { AlertCircleIcon, InfoIcon } from "lucide-react";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { AuthCard } from "@/components/auth-card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useSignOutEmailMutation } from "@/features/auth/api";
import { sessionSlice } from "@/features/auth/session-slice";
import {
  SIGN_IN_COMMON_ROUTE,
  WORKSPACES_ROUTE,
} from "@/features/auth/sign-in/routes";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppSelector } from "@/lib/store/hooks";
import { toast } from "@/lib/toast";

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INCOMPLETE_LINK_TITLE = "This sign-out link is incomplete";
const INCOMPLETE_LINK_MESSAGE =
  "It's missing part of its address, so no session has been signed out.";
const INVALID_LINK_MESSAGE = "Sign-out link is invalid or expired";
const INVALID_REQUEST_BODY_MESSAGE = "Invalid request body";
const COULD_NOT_SIGN_OUT_TITLE = "Couldn't sign out this session";
const FOOTER_LINK_CLASS =
  "font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80";

function formatErrorMessage(error: ApiError): string {
  if (error.status !== null && error.status >= 500) {
    return SERVER_ERROR_MESSAGE;
  }
  return error.message;
}

export function SignOutEmailPage({ signature }: { signature: string }) {
  const isAuthenticated = useAppSelector(
    sessionSlice.selectors.selectIsAuthenticated,
  );
  const [signOutEmail, { isLoading }] = useSignOutEmailMutation();
  const [status, setStatus] = useState<"idle" | "done">("idle");
  const [formError, setFormError] = useState<string | null>(null);
  const [linkInvalid, setLinkInvalid] = useState(false);
  const incompleteNotified = useRef(false);

  useEffect(() => {
    if (signature !== "" || incompleteNotified.current) {
      return;
    }
    incompleteNotified.current = true;
    toast.error({
      title: INCOMPLETE_LINK_TITLE,
      description: INCOMPLETE_LINK_MESSAGE,
    });
  }, [signature]);

  const primaryNavHref = isAuthenticated
    ? WORKSPACES_ROUTE
    : SIGN_IN_COMMON_ROUTE;
  const primaryNavLabel = isAuthenticated
    ? "Go to workspaces"
    : "Sign in to your account";

  const handleConfirm = async () => {
    if (signature === "") {
      return;
    }
    setFormError(null);
    setLinkInvalid(false);

    try {
      await signOutEmail({ signature }).unwrap();
      setStatus("done");
      toast.success({
        title: "This session is signed out",
        description:
          "It can no longer access your account. Other active sessions stay signed in.",
      });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      setFormError(message);
      toast.error({ title: COULD_NOT_SIGN_OUT_TITLE, description: message });
      if (
        apiError.status === 413 ||
        (apiError.status === 400 &&
          (apiError.message === INVALID_LINK_MESSAGE ||
            apiError.message === INVALID_REQUEST_BODY_MESSAGE))
      ) {
        setLinkInvalid(true);
      }
    }
  };

  const recoveryFooter = (subject: string) =>
    isAuthenticated ? (
      `Didn't recognize ${subject}? Sign out first, then reset your password.`
    ) : (
      <span>
        Didn't recognize {subject}?{" "}
        <Link href="/reset-password/init" className={FOOTER_LINK_CLASS}>
          Reset your password
        </Link>
      </span>
    );

  if (signature === "") {
    return (
      <AuthCard
        title={INCOMPLETE_LINK_TITLE}
        description={INCOMPLETE_LINK_MESSAGE}
        footer={recoveryFooter("that sign-in")}
      >
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href={primaryNavHref} />}
        >
          {primaryNavLabel}
        </Button>
      </AuthCard>
    );
  }

  if (linkInvalid) {
    return (
      <AuthCard
        title="This sign-out link can't be used"
        description="It may have expired or already been used. No session has been signed out."
        footer={recoveryFooter("that sign-in")}
      >
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden="true" />
          <AlertDescription>
            {formError ?? INVALID_LINK_MESSAGE}
          </AlertDescription>
        </Alert>
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href={primaryNavHref} />}
        >
          {primaryNavLabel}
        </Button>
      </AuthCard>
    );
  }

  if (status === "done") {
    return (
      <AuthCard
        title="This session is signed out"
        description="It can no longer access your account. Other active sessions stay signed in."
        footer={recoveryFooter("that sign-in")}
      >
        <Alert>
          <InfoIcon aria-hidden="true" />
          <AlertTitle>About this browser</AlertTitle>
          <AlertDescription>
            If you opened this link in the same browser as that session, your
            next request will sign you out here too.
          </AlertDescription>
        </Alert>
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href={primaryNavHref} />}
        >
          {primaryNavLabel}
        </Button>
      </AuthCard>
    );
  }

  return (
    <AuthCard
      title="Sign out this session"
      description="Confirm below to end the session linked in your sign-in email."
      footer="This link expires 15 minutes after the sign-in email is sent."
    >
      <Alert>
        <InfoIcon aria-hidden="true" />
        <AlertTitle>What happens next</AlertTitle>
        <AlertDescription>
          That session loses access to your account right away, and anyone using
          it will need to sign in again to continue. If you opened this link in
          the same browser as that session, your next request will sign you out
          here too. Other active sessions stay signed in.
        </AlertDescription>
      </Alert>
      {formError ? (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden="true" />
          <AlertDescription>{formError}</AlertDescription>
        </Alert>
      ) : null}
      <div className="flex flex-col gap-3">
        <Button
          type="button"
          variant="destructive"
          size="lg"
          className="w-full"
          disabled={isLoading}
          onClick={() => void handleConfirm()}
        >
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          {formError ? "Try again" : "Sign out this session"}
        </Button>
        <Button
          variant="outline"
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href={primaryNavHref} />}
        >
          {primaryNavLabel}
        </Button>
      </div>
    </AuthCard>
  );
}
