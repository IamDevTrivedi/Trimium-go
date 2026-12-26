"use client";

import { AlertCircleIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { AuthCard, AuthCardSkeleton } from "@/components/auth-card";
import { PasswordChecklist } from "@/components/password-checklist";
import { PasswordInput } from "@/components/password-input";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";
import { useResetPasswordCompleteMutation } from "@/features/auth/api";
import {
  forgetVerifiedId,
  useVerifiedId,
  VERIFIED_ID_KEYS,
} from "@/features/auth/verified-id";
import { toApiError } from "@/lib/api/response";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  isValidPassword,
  passwordValidationMessage,
} from "@/lib/validation/password";

type ResetPasswordCompleteFormValues = {
  password: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const RESET_LINK_EXPIRED_MESSAGE = "Reset link is invalid or expired";
const PASSWORD_UNCHANGED_MESSAGE =
  "New password must be different from the current password";
const COULD_NOT_COMPLETE_TITLE = "Couldn't set your new password";

export function ResetPasswordCompletePage({ rid }: { rid: string }) {
  "use no memo";

  const router = useRouter();
  const isVerified = useVerifiedId(VERIFIED_ID_KEYS.resetPasswordComplete, rid);

  useEffect(() => {
    if (isVerified === false) {
      toast.warning({
        title: "Verify your reset link first",
        description:
          "Request a reset link, then open it to set your new password.",
      });
      router.replace("/reset-password/init");
    }
  }, [isVerified, router]);
  const [expired, setExpired] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [passwordValue, setPasswordValue] = useState("");
  const [resetPasswordComplete, { isLoading }] =
    useResetPasswordCompleteMutation();

  const { control, handleSubmit, setError } =
    useForm<ResetPasswordCompleteFormValues>({
      mode: "onTouched",
      defaultValues: { password: "" },
    });

  const onSubmit = async (values: ResetPasswordCompleteFormValues) => {
    setFormError(null);

    try {
      await resetPasswordComplete({
        rid,
        password: values.password,
      }).unwrap();
      toast.success({
        title: "Password updated",
        description: "Sign in with your new password.",
      });
      forgetVerifiedId(VERIFIED_ID_KEYS.resetPasswordComplete);
      router.replace("/signin/common");
    } catch (error) {
      const apiError = toApiError(error);
      const message =
        apiError.status !== null && apiError.status >= 500
          ? SERVER_ERROR_MESSAGE
          : apiError.message;
      toast.error({ title: COULD_NOT_COMPLETE_TITLE, description: message });
      if (
        apiError.status === 400 &&
        apiError.message === RESET_LINK_EXPIRED_MESSAGE
      ) {
        setExpired(true);
        return;
      }
      if (
        apiError.status === 400 &&
        (apiError.message === PASSWORD_UNCHANGED_MESSAGE ||
          apiError.message === passwordValidationMessage())
      ) {
        setError(
          "password",
          { message: apiError.message },
          { shouldFocus: true },
        );
        return;
      }
      setFormError(message);
    }
  };

  if (isVerified !== true) {
    return <AuthCardSkeleton />;
  }

  if (expired) {
    return (
      <AuthCard
        title="This reset link can't be used"
        description="It may have expired or already been used. Request a new reset link to continue."
        footer="Reset links expire 10 minutes after you open the link in your email."
      >
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href="/reset-password/init" />}
        >
          Request a new reset link
        </Button>
      </AuthCard>
    );
  }

  return (
    <AuthCard
      title="Set your new password"
      description="Pick a strong password you aren't currently using."
      footer="This page stays valid for 10 minutes after you open the link in your email."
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
            name="password"
            control={control}
            rules={{
              validate: (value) => {
                if (!value) {
                  return "Enter a new password.";
                }
                return isValidPassword(value)
                  ? true
                  : passwordValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="reset-password-complete-password">
                  <span>
                    New password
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
                  id="reset-password-complete-password"
                  placeholder="Enter a new password"
                  autoComplete="new-password"
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                  onChange={(event) => {
                    field.onChange(event);
                    setPasswordValue(event.target.value);
                  }}
                />
                <PasswordChecklist password={passwordValue} />
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
        </FieldGroup>
        <Button type="submit" size="lg" className="w-full" disabled={isLoading}>
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          Set new password
        </Button>
      </form>
    </AuthCard>
  );
}
