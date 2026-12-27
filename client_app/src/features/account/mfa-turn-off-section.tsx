"use client";

import { REGEXP_ONLY_DIGITS } from "input-otp";
import {
  AlertCircleIcon,
  KeyRoundIcon,
  ShieldOffIcon,
  SmartphoneIcon,
} from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { PasswordInput } from "@/components/password-input";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Field,
  FieldContent,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import {
  InputOTP,
  InputOTPGroup,
  InputOTPSlot,
} from "@/components/ui/input-otp";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { authApi, useMfaOffMutation } from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppDispatch } from "@/lib/store/hooks";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  isValidMfaCode,
  MFA_CODE_LENGTH,
  mfaCodeRequiredMessage,
  mfaCodeValidationMessage,
} from "@/lib/validation/mfa";
import {
  isValidPasswordInput,
  passwordInputRequiredMessage,
} from "@/lib/validation/password";

type MfaTurnOffFormValues = {
  password: string;
  code: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INVALID_PASSWORD_MESSAGE = "Invalid password";
const INVALID_MFA_CODE_MESSAGE = "Invalid authentication code";
const MFA_NOT_ENABLED_MESSAGE = "MFA is not enabled";
const COULD_NOT_TURN_OFF_TITLE = "Couldn't turn it off";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

export function MfaTurnOffSection({ deviceName }: { deviceName?: string }) {
  "use no memo";

  const dispatch = useAppDispatch();
  const [mfaOff, { isLoading }] = useMfaOffMutation();
  const [showForm, setShowForm] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const { control, handleSubmit, reset, setError, setValue, setFocus } =
    useForm<MfaTurnOffFormValues>({
      mode: "onTouched",
      defaultValues: { password: "", code: "" },
    });

  useEffect(() => {
    return () => {
      reset();
      setShowForm(false);
      setFormError(null);
    };
  }, [reset]);

  useEffect(() => {
    if (showForm) {
      setFocus("password");
    }
  }, [setFocus, showForm]);

  function handleCancel() {
    reset();
    setFormError(null);
    setShowForm(false);
  }

  const onSubmit = async (values: MfaTurnOffFormValues) => {
    setFormError(null);

    try {
      const result = await mfaOff({
        password: values.password,
        code: values.code,
      }).unwrap();
      reset();
      setShowForm(false);
      toast.success({
        title: result.turned_off
          ? "Two-factor authentication is off"
          : "Two-factor authentication was already off",
        description: "Your password alone protects your account.",
      });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({
        title: COULD_NOT_TURN_OFF_TITLE,
        description: message,
      });
      if (
        apiError.status === 400 &&
        apiError.message === INVALID_PASSWORD_MESSAGE
      ) {
        setError("password", { message }, { shouldFocus: true });
        return;
      }
      if (
        apiError.status === 400 &&
        (apiError.message === mfaCodeValidationMessage() ||
          apiError.message === INVALID_MFA_CODE_MESSAGE)
      ) {
        setValue("code", "", { shouldValidate: false });
        setError("code", { message }, { shouldFocus: true });
        return;
      }
      if (
        apiError.status === 409 &&
        apiError.message === MFA_NOT_ENABLED_MESSAGE
      ) {
        reset();
        setShowForm(false);
        dispatch(authApi.util.invalidateTags(["MfaState"]));
        return;
      }
      setFormError(message);
    }
  };

  if (!showForm) {
    return (
      <div className="flex flex-col gap-5">
        <ItemGroup className="gap-5">
          {deviceName ? (
            <Item role="listitem">
              <ItemMedia variant="icon">
                <SmartphoneIcon aria-hidden="true" />
              </ItemMedia>
              <ItemContent className="min-w-0 gap-1.5">
                <ItemTitle>Authenticator app</ItemTitle>
                <p className="text-sm text-foreground">{deviceName}</p>
                <ItemDescription className="line-clamp-none">
                  To switch to another app or device, turn two-factor
                  authentication off and set it up again.
                </ItemDescription>
              </ItemContent>
            </Item>
          ) : null}
          <Item role="listitem">
            <ItemMedia variant="icon">
              <KeyRoundIcon aria-hidden="true" />
            </ItemMedia>
            <ItemContent className="min-w-0 gap-1.5">
              <ItemTitle>Lost your authenticator app?</ItemTitle>
              <ItemDescription className="line-clamp-none">
                Recovery codes were shown once during setup. Use one with your
                password to turn two-factor authentication off and regain
                access.
              </ItemDescription>
            </ItemContent>
            <ItemActions className="basis-full justify-end sm:basis-auto sm:justify-start">
              <Link
                href="/mfa/forgot"
                className={buttonVariants({ variant: "outline", size: "sm" })}
              >
                Use a recovery code
              </Link>
            </ItemActions>
          </Item>
        </ItemGroup>
        <Separator />
        <Item>
          <ItemMedia variant="icon">
            <ShieldOffIcon aria-hidden="true" />
          </ItemMedia>
          <ItemContent className="min-w-0 gap-1.5">
            <ItemTitle>Turn off two-factor authentication</ItemTitle>
            <ItemDescription className="line-clamp-none">
              Requires your password and a code from your authenticator app.
            </ItemDescription>
          </ItemContent>
          <ItemActions className="basis-full justify-end sm:basis-auto sm:justify-start">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => {
                setFormError(null);
                setShowForm(true);
              }}
            >
              Turn off…
            </Button>
          </ItemActions>
        </Item>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-5">
      <Alert variant="destructive">
        <ShieldOffIcon aria-hidden="true" />
        <AlertDescription>
          Your password alone will protect your account, and your recovery codes
          will stop working. You stay signed in on every device. We&apos;ll also
          email you to confirm it was you.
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
            name="password"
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
                  <FieldLabel htmlFor="mfa-turn-off-password">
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
                  <FieldError errors={[fieldState.error]} />
                </FieldContent>
                <div className="flex min-w-0 flex-1 flex-col gap-2">
                  <PasswordInput
                    {...field}
                    id="mfa-turn-off-password"
                    placeholder="Enter your password"
                    autoComplete="current-password"
                    aria-required="true"
                    aria-invalid={fieldState.invalid}
                  />
                </div>
              </Field>
            )}
          />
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
              <Field
                orientation="responsive"
                data-invalid={fieldState.invalid || undefined}
              >
                <FieldContent>
                  <FieldLabel htmlFor="mfa-turn-off-code">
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
                  <FieldError errors={[fieldState.error]} />
                </FieldContent>
                <div className="flex min-w-0 flex-1 flex-col gap-2">
                  <InputOTP
                    {...field}
                    id="mfa-turn-off-code"
                    maxLength={MFA_CODE_LENGTH}
                    pattern={REGEXP_ONLY_DIGITS}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    aria-required="true"
                    aria-invalid={fieldState.invalid}
                  >
                    <InputOTPGroup>
                      <InputOTPSlot
                        index={0}
                        aria-invalid={fieldState.invalid}
                      />
                      <InputOTPSlot
                        index={1}
                        aria-invalid={fieldState.invalid}
                      />
                      <InputOTPSlot
                        index={2}
                        aria-invalid={fieldState.invalid}
                      />
                      <InputOTPSlot
                        index={3}
                        aria-invalid={fieldState.invalid}
                      />
                      <InputOTPSlot
                        index={4}
                        aria-invalid={fieldState.invalid}
                      />
                      <InputOTPSlot
                        index={5}
                        aria-invalid={fieldState.invalid}
                      />
                    </InputOTPGroup>
                  </InputOTP>
                </div>
              </Field>
            )}
          />
        </FieldGroup>
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="outline"
            disabled={isLoading}
            onClick={handleCancel}
          >
            Cancel
          </Button>
          <Button type="submit" variant="destructive" disabled={isLoading}>
            {isLoading ? (
              <Spinner data-icon="inline-start" aria-hidden="true" />
            ) : null}
            Turn off
          </Button>
        </div>
      </form>
    </div>
  );
}
