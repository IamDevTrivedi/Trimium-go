"use client";

import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { AuthCard, AuthCardSkeleton } from "@/components/auth-card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { useResetPasswordInitMutation } from "@/features/auth/api";
import { sessionSlice } from "@/features/auth/session-slice";
import { WORKSPACES_ROUTE } from "@/features/auth/sign-in/routes";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppSelector } from "@/lib/store/hooks";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  emailRequiredMessage,
  emailValidationMessage,
  isValidEmail,
} from "@/lib/validation/email";

type ResetPasswordInitFormValues = {
  email: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";

const EMAIL_FIELD_ERRORS = new Set([
  "Email aliases are not allowed",
  "Email must be lowercase",
  "Invalid email address",
]);

function formatErrorMessage(error: ApiError): string {
  if (error.status !== null && error.status >= 500) {
    return SERVER_ERROR_MESSAGE;
  }
  return error.message;
}

function notifyResetLinkRequested(email: string): void {
  toast.success({
    title: "Check your inbox",
    description: `If an account exists for ${email}, a password reset link is on its way.`,
  });
}

export function ResetPasswordInitPage() {
  "use no memo";

  const router = useRouter();
  const isAuthenticated = useAppSelector(
    sessionSlice.selectors.selectIsAuthenticated,
  );
  const isSessionUnknown = useAppSelector(
    sessionSlice.selectors.selectIsSessionUnknown,
  );
  const [sentEmail, setSentEmail] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [resetPasswordInit, { isLoading }] = useResetPasswordInitMutation();

  const { control, handleSubmit, setError } =
    useForm<ResetPasswordInitFormValues>({
      mode: "onTouched",
      defaultValues: { email: "" },
    });

  useEffect(() => {
    if (isAuthenticated) {
      router.replace(WORKSPACES_ROUTE);
    }
  }, [isAuthenticated, router]);

  const onSubmit = async (values: ResetPasswordInitFormValues) => {
    setFormError(null);
    const email = values.email.trim();

    try {
      await resetPasswordInit({ email }).unwrap();
      setSentEmail(email);
      notifyResetLinkRequested(email);
    } catch (error) {
      const apiError = toApiError(error);
      toast.error({
        title: "Couldn't send the reset link",
        description: formatErrorMessage(apiError),
      });
      if (apiError.status === 400 && EMAIL_FIELD_ERRORS.has(apiError.message)) {
        setError("email", { message: apiError.message }, { shouldFocus: true });
        return;
      }
      setFormError(formatErrorMessage(apiError));
    }
  };

  const handleResend = async () => {
    if (!sentEmail) {
      return;
    }
    setFormError(null);

    try {
      await resetPasswordInit({ email: sentEmail }).unwrap();
      notifyResetLinkRequested(sentEmail);
    } catch (error) {
      const apiError = toApiError(error);
      setFormError(formatErrorMessage(apiError));
      toast.error({
        title: "Couldn't resend the reset link",
        description: formatErrorMessage(apiError),
      });
    }
  };

  if (isAuthenticated || isSessionUnknown) {
    return <AuthCardSkeleton />;
  }

  if (sentEmail !== null) {
    return (
      <AuthCard
        title="Check your inbox"
        footer="Open the link in this browser on the same network. Expires in 5 minutes."
      >
        <p className="text-center text-sm/relaxed text-muted-foreground">
          If an account exists for{" "}
          <strong className="font-medium text-foreground">{sentEmail}</strong>,
          a password reset link is on its way.
        </p>
        {formError ? (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden="true" />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        ) : null}
        <div className="flex flex-col gap-3">
          <Button
            type="button"
            size="lg"
            className="w-full"
            disabled={isLoading}
            onClick={() => void handleResend()}
          >
            {isLoading ? <Spinner data-icon="inline-start" /> : null}
            Resend email
          </Button>
          <Button
            type="button"
            variant="outline"
            size="lg"
            className="w-full"
            disabled={isLoading}
            onClick={() => {
              setSentEmail(null);
              setFormError(null);
            }}
          >
            Use a different email
          </Button>
        </div>
      </AuthCard>
    );
  }

  return (
    <AuthCard
      title="Reset your password"
      description="Enter your email address and we'll send you a link to choose a new one."
      footer={
        <span>
          Remember your password?{" "}
          <Link
            href="/signin/common"
            className="font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80"
          >
            Sign in to your account
          </Link>
        </span>
      }
    >
      <form
        noValidate
        onSubmit={handleSubmit(onSubmit, toastInvalidForm)}
        className="flex flex-col gap-5"
      >
        {formError ? (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden="true" />
            <AlertDescription>{formError}</AlertDescription>
          </Alert>
        ) : null}
        <FieldGroup>
          <Controller
            name="email"
            control={control}
            rules={{
              validate: (value) => {
                const trimmed = value.trim();
                if (!trimmed) {
                  return emailRequiredMessage();
                }
                return isValidEmail(trimmed)
                  ? true
                  : emailValidationMessage(trimmed);
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="reset-password-init-email">
                  <span>
                    Email
                    <span
                      aria-hidden="true"
                      className="ml-0.5 text-xs font-normal text-destructive"
                    >
                      *
                    </span>
                  </span>
                </FieldLabel>
                <Input
                  {...field}
                  id="reset-password-init-email"
                  type="email"
                  placeholder="you@example.com"
                  autoComplete="email"
                  autoCapitalize="none"
                  spellCheck={false}
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Use a lowercase address without a “+” alias.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
        </FieldGroup>
        <Button type="submit" size="lg" className="w-full" disabled={isLoading}>
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          Send reset link
        </Button>
      </form>
    </AuthCard>
  );
}
