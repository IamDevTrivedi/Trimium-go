"use client";

import { AlertCircleIcon, InfoIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { PasswordInput } from "@/components/password-input";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Field,
  FieldContent,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { useChangePasswordMutation } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  isValidPassword,
  isValidPasswordInput,
  passwordInputRequiredMessage,
  passwordValidationMessage,
} from "@/lib/validation/password";
import { PasswordStrengthMeter } from "./password-strength-meter";

type ChangePasswordFormValues = {
  current_password: string;
  new_password: string;
  confirm_password: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INVALID_CURRENT_PASSWORD_MESSAGE = "Invalid current password";
const PASSWORD_UNCHANGED_MESSAGE =
  "New password must be different from the current password";
const PASSWORD_MISMATCH_MESSAGE = "Passwords do not match.";
const COULD_NOT_CHANGE_PASSWORD_TITLE = "Couldn't change your password";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

export function ChangePasswordSection({ email }: { email: string }) {
  "use no memo";

  const [changePassword, { isLoading }] = useChangePasswordMutation();
  const [passwordValue, setPasswordValue] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const { control, handleSubmit, reset, setError, getValues } =
    useForm<ChangePasswordFormValues>({
      mode: "onTouched",
      defaultValues: {
        current_password: "",
        new_password: "",
        confirm_password: "",
      },
    });

  useEffect(() => {
    return () => {
      reset();
      setPasswordValue("");
      setFormError(null);
    };
  }, [reset]);

  const onSubmit = async (values: ChangePasswordFormValues) => {
    setFormError(null);

    try {
      await changePassword({
        current_password: values.current_password,
        new_password: values.new_password,
      }).unwrap();
      reset();
      setPasswordValue("");
      toast.success({
        title: "Password updated",
        description:
          "All other devices were signed out. This device stays signed in.",
      });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({
        title: COULD_NOT_CHANGE_PASSWORD_TITLE,
        description: message,
      });
      if (
        apiError.status === 400 &&
        apiError.message === INVALID_CURRENT_PASSWORD_MESSAGE
      ) {
        setError("current_password", { message }, { shouldFocus: true });
        return;
      }
      if (
        apiError.status === 400 &&
        (apiError.message === PASSWORD_UNCHANGED_MESSAGE ||
          apiError.message === passwordValidationMessage())
      ) {
        setError("new_password", { message }, { shouldFocus: true });
        return;
      }
      setFormError(message);
    }
  };

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle>Password</CardTitle>
        <CardDescription>
          Change your password. Pick one you don&apos;t use anywhere else.
        </CardDescription>
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <Alert>
          <InfoIcon aria-hidden="true" />
          <AlertTitle>What happens next</AlertTitle>
          <AlertDescription>
            Changing your password signs out every other device signed in to
            your account. This device stays signed in, and your authenticator
            app and recovery codes keep working. We&apos;ll also email you at{" "}
            <span className="font-medium">{email}</span> to confirm it was you.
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
          <FieldGroup className="**:data-[slot=field-content]:@md/field-group:min-w-48">
            <Controller
              name="current_password"
              control={control}
              rules={{
                validate: (value) =>
                  isValidPasswordInput(value)
                    ? true
                    : passwordInputRequiredMessage(),
              }}
              render={({ field, fieldState }) => (
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-current-password">
                      <span>
                        Current password
                        <span
                          aria-hidden="true"
                          className="ml-0.5 text-xs font-normal text-destructive"
                        >
                          *
                        </span>
                      </span>
                    </FieldLabel>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <PasswordInput
                      {...field}
                      id="account-current-password"
                      placeholder="Enter your current password"
                      autoComplete="current-password"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
                </Field>
              )}
            />
            <Controller
              name="new_password"
              control={control}
              rules={{
                validate: (value) =>
                  !isValidPassword(value)
                    ? passwordValidationMessage()
                    : value === getValues("current_password")
                      ? PASSWORD_UNCHANGED_MESSAGE
                      : true,
              }}
              render={({ field, fieldState }) => (
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-new-password">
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
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <PasswordInput
                      {...field}
                      id="account-new-password"
                      placeholder="Enter a new password"
                      autoComplete="new-password"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                      onChange={(event) => {
                        field.onChange(event);
                        setPasswordValue(event.target.value);
                      }}
                    />
                    <PasswordStrengthMeter password={passwordValue} />
                  </div>
                </Field>
              )}
            />
            <Controller
              name="confirm_password"
              control={control}
              rules={{
                validate: (value) =>
                  value === getValues("new_password")
                    ? true
                    : PASSWORD_MISMATCH_MESSAGE,
              }}
              render={({ field, fieldState }) => (
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-confirm-password">
                      <span>
                        Confirm new password
                        <span
                          aria-hidden="true"
                          className="ml-0.5 text-xs font-normal text-destructive"
                        >
                          *
                        </span>
                      </span>
                    </FieldLabel>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <PasswordInput
                      {...field}
                      id="account-confirm-password"
                      placeholder="Confirm your new password"
                      autoComplete="new-password"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
                </Field>
              )}
            />
          </FieldGroup>
          <div className="flex justify-end">
            <Button type="submit" disabled={isLoading}>
              {isLoading ? (
                <Spinner data-icon="inline-start" aria-hidden="true" />
              ) : null}
              Update password
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
