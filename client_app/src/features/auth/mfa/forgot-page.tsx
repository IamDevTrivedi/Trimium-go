"use client";

import { AlertCircleIcon, ShieldOffIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { AuthCard } from "@/components/auth-card";
import { PasswordInput } from "@/components/password-input";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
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
import { useMfaForgotMutation } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  emailRequiredMessage,
  emailValidationMessage,
  isValidEmail,
} from "@/lib/validation/email";
import {
  isValidMfaRecoveryCode,
  mfaRecoveryCodeRequiredMessage,
  mfaRecoveryCodeValidationMessage,
  RECOVERY_CODE_LENGTH,
} from "@/lib/validation/mfa";
import {
  isValidPasswordInput,
  passwordInputRequiredMessage,
} from "@/lib/validation/password";

type MfaForgotFormValues = {
  email: string;
  password: string;
  recovery_code: string;
  confirmation: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INVALID_PASSWORD_MESSAGE = "Invalid password";
const CONFIRMATION_PHRASE = "I understand";
const COULD_NOT_TURN_OFF_TITLE = "Couldn't turn off two-factor authentication";

const EMAIL_FIELD_ERRORS = new Set([
  "Email aliases are not allowed",
  "Email must be lowercase",
  "Invalid email address",
]);

function confirmationRequiredMessage(): string {
  return `Type “${CONFIRMATION_PHRASE}” to confirm.`;
}

function confirmationMismatchMessage(): string {
  return `That doesn't match. Type “${CONFIRMATION_PHRASE}” to confirm.`;
}

function formatErrorMessage(error: ApiError): string {
  if (error.status !== null && error.status >= 500) {
    return SERVER_ERROR_MESSAGE;
  }
  return error.message;
}

export function MfaForgotPage() {
  "use no memo";

  const router = useRouter();
  const [formError, setFormError] = useState<string | null>(null);
  const [mfaForgot, { isLoading }] = useMfaForgotMutation();

  const { control, handleSubmit, setError } = useForm<MfaForgotFormValues>({
    mode: "onTouched",
    defaultValues: {
      email: "",
      password: "",
      recovery_code: "",
      confirmation: "",
    },
  });

  const onSubmit = async (values: MfaForgotFormValues) => {
    setFormError(null);

    try {
      await mfaForgot({
        email: values.email.trim(),
        password: values.password,
        recovery_code: values.recovery_code.trim(),
      }).unwrap();
      toast.success({
        title: "Two-factor authentication turned off",
        description: "Sign in with your email address and password.",
      });
      router.replace("/signin/common");
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({ title: COULD_NOT_TURN_OFF_TITLE, description: message });
      if (apiError.status === 400 && EMAIL_FIELD_ERRORS.has(apiError.message)) {
        setError("email", { message }, { shouldFocus: true });
        return;
      }
      if (
        apiError.status === 400 &&
        apiError.message === INVALID_PASSWORD_MESSAGE
      ) {
        setError("password", { message }, { shouldFocus: true });
        return;
      }
      if (
        apiError.status === 400 &&
        apiError.message === mfaRecoveryCodeValidationMessage()
      ) {
        setError("recovery_code", { message }, { shouldFocus: true });
        return;
      }
      setFormError(message);
    }
  };

  return (
    <AuthCard
      title="Turn off two-factor authentication"
      description="Enter your email address, password, and a recovery code to confirm it's you."
      footer={
        <span>
          Changed your mind?{" "}
          <Link
            href="/signin/common"
            className="font-medium text-foreground underline underline-offset-4 transition-colors hover:text-foreground/80"
          >
            Sign in
          </Link>
        </span>
      }
    >
      <Alert variant="destructive">
        <ShieldOffIcon aria-hidden="true" />
        <AlertTitle>
          This removes two-factor protection from your account
        </AlertTitle>
        <AlertDescription>
          After this, your account is accessible with just your email address
          and password. Anyone who gets hold of them can sign in, and no code
          from your authenticator app will stop them.
        </AlertDescription>
      </Alert>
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
                <FieldLabel htmlFor="mfa-forgot-email">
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
                  id="mfa-forgot-email"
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
                <FieldLabel htmlFor="mfa-forgot-password">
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
                  id="mfa-forgot-password"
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
          <Controller
            name="recovery_code"
            control={control}
            rules={{
              validate: (value) => {
                const trimmed = value.trim();
                if (!trimmed) {
                  return mfaRecoveryCodeRequiredMessage();
                }
                return isValidMfaRecoveryCode(trimmed)
                  ? true
                  : mfaRecoveryCodeValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="mfa-forgot-recovery-code">
                  <span>
                    Recovery code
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
                  id="mfa-forgot-recovery-code"
                  type="text"
                  placeholder="Enter a recovery code"
                  autoComplete="off"
                  autoCapitalize="none"
                  spellCheck={false}
                  maxLength={RECOVERY_CODE_LENGTH}
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  A 10-character code you saved when setting up two-factor
                  authentication.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
          <Controller
            name="confirmation"
            control={control}
            rules={{
              validate: (value) => {
                if (!value.trim()) {
                  return confirmationRequiredMessage();
                }
                return value.trim().toLowerCase() ===
                  CONFIRMATION_PHRASE.toLowerCase()
                  ? true
                  : confirmationMismatchMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="mfa-forgot-confirmation">
                  <span>
                    I understand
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
                  id="mfa-forgot-confirmation"
                  type="text"
                  placeholder={CONFIRMATION_PHRASE}
                  autoComplete="off"
                  spellCheck={false}
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Type “{CONFIRMATION_PHRASE}” to confirm.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
        </FieldGroup>
        <Button
          type="submit"
          variant="destructive"
          size="lg"
          className="w-full"
          disabled={isLoading}
        >
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          Turn off two-factor authentication
        </Button>
      </form>
    </AuthCard>
  );
}
