"use client";

import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { AuthCard, AuthCardSkeleton } from "@/components/auth-card";
import { PasswordInput } from "@/components/password-input";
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
import { useSignInMutation } from "@/features/auth/api";
import { sessionSlice } from "@/features/auth/session-slice";
import type { SignInRequest } from "@/features/auth/types";
import {
  isSafeNextPath,
  resolveNextPath,
} from "@/features/navigation/navigation";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppSelector } from "@/lib/store/hooks";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  emailRequiredMessage,
  emailValidationMessage,
  isValidEmail,
} from "@/lib/validation/email";
import {
  isValidPasswordInput,
  passwordInputRequiredMessage,
} from "@/lib/validation/password";
import { rememberPendingSignIn } from "./pending-sign-in";
import { SIGN_IN_WITH_MFA_ROUTE } from "./routes";

type SignInCommonFormValues = {
  email: string;
  password: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const COULD_NOT_SIGN_IN_TITLE = "Couldn't sign in";
const INVALID_PASSWORD_MESSAGE = "Invalid password";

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

export function SignInCommonPage() {
  "use no memo";

  const router = useRouter();
  const searchParams = useSearchParams();
  const nextParam = searchParams.get("next");
  const nextDestination = resolveNextPath(nextParam);
  const isAuthenticated = useAppSelector(
    sessionSlice.selectors.selectIsAuthenticated,
  );
  const isSessionUnknown = useAppSelector(
    sessionSlice.selectors.selectIsSessionUnknown,
  );
  const [formError, setFormError] = useState<string | null>(null);
  const [signIn, { isLoading }] = useSignInMutation();

  const { control, handleSubmit, setError, reset } =
    useForm<SignInCommonFormValues>({
      mode: "onTouched",
      defaultValues: { email: "", password: "" },
    });

  useEffect(() => {
    if (isAuthenticated) {
      router.replace(nextDestination);
    }
  }, [isAuthenticated, nextDestination, router]);

  const onSubmit = async (values: SignInCommonFormValues) => {
    setFormError(null);
    const request: SignInRequest = {
      email: values.email.trim(),
      password: values.password,
    };

    try {
      const result = await signIn(request).unwrap();
      reset();
      if (result.flow === "SHOW_MFA_PAGE") {
        rememberPendingSignIn({
          ...request,
          deviceName: result.device_name ?? "",
        });
        toast.info({
          title: "Two-factor code needed",
          description: "Enter the 6-digit code from your authenticator app.",
        });
        router.replace(
          isSafeNextPath(nextParam)
            ? `${SIGN_IN_WITH_MFA_ROUTE}?next=${encodeURIComponent(nextParam)}`
            : SIGN_IN_WITH_MFA_ROUTE,
        );
        return;
      }
      toast.success({ title: "Signed in" });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({ title: COULD_NOT_SIGN_IN_TITLE, description: message });
      if (apiError.status === 400 && EMAIL_FIELD_ERRORS.has(apiError.message)) {
        setError("email", { message }, { shouldFocus: true });
        return;
      }
      setFormError(message);
    }
  };

  if (isAuthenticated || isSessionUnknown) {
    return <AuthCardSkeleton />;
  }

  return (
    <AuthCard
      title="Sign in to your account"
      description="Enter your email address and password to continue."
      footer={
        <span className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1">
          <span>
            Don't have an account?{" "}
            <Link
              href="/signup/init"
              className="font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80"
            >
              Create one
            </Link>
          </span>
          <span>
            Forgot your password?{" "}
            <Link
              href="/reset-password/init"
              className="font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80"
            >
              Reset it
            </Link>
          </span>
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
                <FieldLabel htmlFor="sign-in-common-email">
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
                  id="sign-in-common-email"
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
          <Controller
            name="password"
            control={control}
            rules={{
              validate: (value) => {
                if (!value) {
                  return passwordInputRequiredMessage();
                }
                return isValidPasswordInput(value)
                  ? true
                  : INVALID_PASSWORD_MESSAGE;
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="sign-in-common-password">
                  <span>
                    Password
                    <span
                      aria-hidden="true"
                      className="ml-0.5 text-xs font-normal text-destructive"
                    >
                      *
                    </span>
                  </span>
                </FieldLabel>
                <PasswordInput
                  {...field}
                  id="sign-in-common-password"
                  placeholder="Enter your password"
                  autoComplete="current-password"
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  The password you sign in with.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
        </FieldGroup>
        <Button type="submit" size="lg" className="w-full" disabled={isLoading}>
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          Sign in
        </Button>
      </form>
    </AuthCard>
  );
}
