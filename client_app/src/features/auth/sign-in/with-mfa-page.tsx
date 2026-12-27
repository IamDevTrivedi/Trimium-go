"use client";

import { REGEXP_ONLY_DIGITS } from "input-otp";
import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";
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
import {
  InputOTP,
  InputOTPGroup,
  InputOTPSlot,
} from "@/components/ui/input-otp";
import { Spinner } from "@/components/ui/spinner";
import { useSignInWithMfaMutation } from "@/features/auth/api";
import { sessionSlice } from "@/features/auth/session-slice";
import { usePendingSignIn } from "@/features/auth/sign-in/pending-sign-in";
import { SIGN_IN_COMMON_ROUTE } from "@/features/auth/sign-in/routes";
import type { SignInWithMfaRequest } from "@/features/auth/types";
import {
  isSafeNextPath,
  resolveNextPath,
} from "@/features/navigation/navigation";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppSelector } from "@/lib/store/hooks";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  isValidMfaCode,
  MFA_CODE_LENGTH,
  mfaCodeRequiredMessage,
  mfaCodeValidationMessage,
} from "@/lib/validation/mfa";

type SignInWithMfaFormValues = {
  code: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const COULD_NOT_SIGN_IN_TITLE = "Couldn't sign in";
const INVALID_MFA_CODE_MESSAGE = "Invalid authentication code";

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

export function SignInWithMfaPage() {
  "use no memo";

  const router = useRouter();
  const searchParams = useSearchParams();
  const nextParam = searchParams.get("next");
  const nextDestination = resolveNextPath(nextParam);
  const signInCommonHref = isSafeNextPath(nextParam)
    ? `${SIGN_IN_COMMON_ROUTE}?next=${encodeURIComponent(nextParam)}`
    : SIGN_IN_COMMON_ROUTE;
  const isAuthenticated = useAppSelector(
    sessionSlice.selectors.selectIsAuthenticated,
  );
  const isSessionUnknown = useAppSelector(
    sessionSlice.selectors.selectIsSessionUnknown,
  );
  const pendingSignIn = usePendingSignIn();
  const bounceNotified = useRef(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [signInWithMfa, { isLoading }] = useSignInWithMfaMutation();

  const { control, handleSubmit, setError, setValue, reset } =
    useForm<SignInWithMfaFormValues>({
      mode: "onTouched",
      defaultValues: { code: "" },
    });

  useEffect(() => {
    if (isAuthenticated) router.replace(nextDestination);
  }, [isAuthenticated, nextDestination, router]);

  useEffect(() => {
    if (pendingSignIn === null) {
      return;
    }
    bounceNotified.current = false;
    reset();
    setFormError(null);
  }, [pendingSignIn, reset]);

  useEffect(() => {
    if (
      pendingSignIn !== null ||
      isAuthenticated ||
      isSessionUnknown ||
      bounceNotified.current
    ) {
      return;
    }
    bounceNotified.current = true;
    toast.warning({
      title: "Sign in to continue",
      description: "Enter your email address and password first.",
    });
    router.replace(signInCommonHref);
  }, [
    pendingSignIn,
    isAuthenticated,
    isSessionUnknown,
    router,
    signInCommonHref,
  ]);

  const onSubmit = async (values: SignInWithMfaFormValues) => {
    if (pendingSignIn === null) {
      return;
    }
    setFormError(null);
    const request: SignInWithMfaRequest = {
      email: pendingSignIn.email,
      password: pendingSignIn.password,
      code: values.code,
    };

    try {
      await signInWithMfa(request).unwrap();
      reset();
      toast.success({ title: "Signed in" });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({ title: COULD_NOT_SIGN_IN_TITLE, description: message });
      const isCodeRejected =
        apiError.status === 400 &&
        (apiError.message === mfaCodeValidationMessage() ||
          apiError.message === INVALID_MFA_CODE_MESSAGE);
      if (isCodeRejected) {
        setValue("code", "", { shouldValidate: false });
        setError("code", { message }, { shouldFocus: true });
        return;
      }
      const isCredentialsStale =
        apiError.status === 401 ||
        apiError.status === 409 ||
        (apiError.status === 400 && EMAIL_FIELD_ERRORS.has(apiError.message));
      if (isCredentialsStale) {
        router.replace(signInCommonHref);
        return;
      }
      setFormError(message);
    }
  };

  if (isAuthenticated || isSessionUnknown || pendingSignIn === null) {
    return <AuthCardSkeleton />;
  }

  const trimmedDeviceName = pendingSignIn.deviceName.trim();
  const deviceLabel = trimmedDeviceName
    ? `“${trimmedDeviceName}”`
    : "your authenticator app";

  return (
    <AuthCard
      title="Verify your sign-in"
      description={`Enter the 6-digit code from ${deviceLabel} to finish signing in as ${pendingSignIn.email}.`}
      footer={
        <span>
          Lost your authenticator app?{" "}
          <Link
            href="/mfa/forgot"
            className="font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80"
          >
            Turn off two-factor authentication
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
            name="code"
            control={control}
            rules={{
              validate: (value) => {
                if (!value) {
                  return mfaCodeRequiredMessage();
                }
                return isValidMfaCode(value)
                  ? true
                  : mfaCodeValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="sign-in-with-mfa-code">
                  <span>
                    Authentication code
                    <span
                      aria-hidden="true"
                      className="ml-0.5 text-xs font-normal text-destructive"
                    >
                      *
                    </span>
                  </span>
                </FieldLabel>
                <InputOTP
                  {...field}
                  id="sign-in-with-mfa-code"
                  containerClassName="justify-center"
                  maxLength={MFA_CODE_LENGTH}
                  pattern={REGEXP_ONLY_DIGITS}
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                >
                  <InputOTPGroup>
                    <InputOTPSlot index={0} aria-invalid={fieldState.invalid} />
                    <InputOTPSlot index={1} aria-invalid={fieldState.invalid} />
                    <InputOTPSlot index={2} aria-invalid={fieldState.invalid} />
                    <InputOTPSlot index={3} aria-invalid={fieldState.invalid} />
                    <InputOTPSlot index={4} aria-invalid={fieldState.invalid} />
                    <InputOTPSlot index={5} aria-invalid={fieldState.invalid} />
                  </InputOTPGroup>
                </InputOTP>
                <FieldDescription>
                  The code currently shown in your authenticator app.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
        </FieldGroup>
        <div className="flex flex-col gap-3">
          <Button
            type="submit"
            size="lg"
            className="w-full"
            disabled={isLoading}
          >
            {isLoading ? <Spinner data-icon="inline-start" /> : null}
            Verify and sign in
          </Button>
          <Button
            type="button"
            variant="outline"
            size="lg"
            className="w-full"
            disabled={isLoading}
            onClick={() => router.replace(signInCommonHref)}
          >
            Use a different account
          </Button>
        </div>
      </form>
    </AuthCard>
  );
}
