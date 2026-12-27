"use client";

import { AlertCircleIcon, InfoIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { PasswordInput } from "@/components/password-input";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import {
  authApi,
  useMfaInitMutation,
  useMfaVerifyMutation,
} from "@/features/auth/api";
import { type ApiError, toApiError } from "@/lib/api/response";
import { useAppDispatch } from "@/lib/store/hooks";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  isValidMfaDeviceName,
  MFA_DEVICE_NAME_MAX_LENGTH,
  mfaCodeValidationMessage,
  mfaDeviceNameRequiredMessage,
  mfaDeviceNameValidationMessage,
} from "@/lib/validation/mfa";
import {
  isValidPasswordInput,
  passwordInputRequiredMessage,
} from "@/lib/validation/password";
import { MfaSetupAuthenticatorStep } from "./mfa-setup-authenticator-step";
import { MfaSetupRecoveryCodesStep } from "./mfa-setup-recovery-codes-step";

type SetupStep = "start" | "details" | "authenticator" | "recovery";

type MfaInitFormValues = {
  device_name: string;
  password: string;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const INVALID_PASSWORD_MESSAGE = "Invalid password";
const INVALID_MFA_CODE_MESSAGE = "Invalid authentication code";
const MFA_ALREADY_ENABLED_MESSAGE = "MFA is already enabled";
const MFA_SETUP_NOT_STARTED_MESSAGE = "MFA setup has not started";
const MFA_SETUP_EXPIRED_MESSAGE = "MFA setup has expired, start again";
const COULD_NOT_START_TITLE = "Couldn't start the setup";
const COULD_NOT_TURN_ON_TITLE = "Couldn't turn it on";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

export function MfaSetupSection() {
  "use no memo";

  const dispatch = useAppDispatch();
  const [
    mfaInit,
    { data: initData, isLoading: isInitializing, reset: resetInit },
  ] = useMfaInitMutation();
  const [mfaVerify, { isLoading: isVerifying }] = useMfaVerifyMutation();

  const [step, setStep] = useState<SetupStep>("start");
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [step1Error, setStep1Error] = useState<string | null>(null);
  const [step2Error, setStep2Error] = useState<string | null>(null);
  const reachedRecoveryRef = useRef(false);

  const { control, handleSubmit, reset, setError, setValue, setFocus } =
    useForm<MfaInitFormValues>({
      mode: "onTouched",
      defaultValues: { device_name: "", password: "" },
    });

  const unmountCleanupRef = useRef({ dispatch, reset, resetInit });

  useEffect(() => {
    unmountCleanupRef.current = { dispatch, reset, resetInit };
  }, [dispatch, reset, resetInit]);

  useEffect(() => {
    return () => {
      const cleanup = unmountCleanupRef.current;
      if (reachedRecoveryRef.current) {
        reachedRecoveryRef.current = false;
        cleanup.dispatch(authApi.util.invalidateTags(["MfaState"]));
      }
      cleanup.resetInit();
      cleanup.reset();
      setRecoveryCodes([]);
      setStep("start");
      setStep1Error(null);
      setStep2Error(null);
    };
  }, []);

  useEffect(() => {
    if (step === "details") {
      setFocus("device_name");
    }
  }, [setFocus, step]);

  function handleCancelSetup() {
    resetInit();
    reset();
    setStep1Error(null);
    setStep2Error(null);
    setStep("start");
  }

  function handleBackToDetails() {
    resetInit();
    setValue("password", "", { shouldValidate: false });
    setStep1Error(null);
    setStep2Error(null);
    setStep("details");
  }

  function handleAlreadyEnabled() {
    resetInit();
    reset();
    setStep1Error(null);
    setStep2Error(null);
    setStep("start");
    dispatch(authApi.util.invalidateTags(["MfaState"]));
  }

  const onInitSubmit = async (values: MfaInitFormValues) => {
    setStep1Error(null);

    try {
      await mfaInit({
        device_name: values.device_name,
        password: values.password,
      }).unwrap();
      setValue("password", "", { shouldValidate: false });
      setStep2Error(null);
      setStep("authenticator");
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({
        title: COULD_NOT_START_TITLE,
        description: message,
      });
      if (
        apiError.status === 400 &&
        apiError.message === mfaDeviceNameValidationMessage()
      ) {
        setError("device_name", { message }, { shouldFocus: true });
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
        apiError.status === 409 &&
        apiError.message === MFA_ALREADY_ENABLED_MESSAGE
      ) {
        handleAlreadyEnabled();
        return;
      }
      setStep1Error(message);
    }
  };

  async function handleVerify(code: string): Promise<{ codeError?: string }> {
    setStep2Error(null);

    try {
      const result = await mfaVerify({ code }).unwrap();
      reachedRecoveryRef.current = true;
      setRecoveryCodes(result.recovery_codes);
      resetInit();
      setStep("recovery");
      toast.success({
        title: "Two-factor authentication is on",
        description: "Save your recovery codes before you leave this page.",
      });
      return {};
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({
        title: COULD_NOT_TURN_ON_TITLE,
        description: message,
      });
      if (
        apiError.status === 400 &&
        (apiError.message === mfaCodeValidationMessage() ||
          apiError.message === INVALID_MFA_CODE_MESSAGE)
      ) {
        return { codeError: message };
      }
      if (
        apiError.status === 400 &&
        (apiError.message === MFA_SETUP_NOT_STARTED_MESSAGE ||
          apiError.message === MFA_SETUP_EXPIRED_MESSAGE)
      ) {
        resetInit();
        setValue("password", "", { shouldValidate: false });
        setStep2Error(null);
        setStep1Error(message);
        setStep("details");
        return {};
      }
      if (
        apiError.status === 409 &&
        apiError.message === MFA_ALREADY_ENABLED_MESSAGE
      ) {
        handleAlreadyEnabled();
        return {};
      }
      setStep2Error(message);
      return {};
    }
  }

  function handleDone() {
    reachedRecoveryRef.current = false;
    setRecoveryCodes([]);
    resetInit();
    reset();
    setStep1Error(null);
    setStep2Error(null);
    setStep("start");
    dispatch(authApi.util.invalidateTags(["MfaState"]));
  }

  if (step === "recovery") {
    return (
      <MfaSetupRecoveryCodesStep codes={recoveryCodes} onDone={handleDone} />
    );
  }

  if (step === "authenticator" && initData) {
    return (
      <MfaSetupAuthenticatorStep
        url={initData.url}
        secret={initData.secret}
        pending={isVerifying}
        formError={step2Error}
        onVerify={handleVerify}
        onBack={handleBackToDetails}
      />
    );
  }

  if (step === "details") {
    return (
      <div className="flex flex-col gap-5">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="outline">Step 1 of 3</Badge>
          <h2 className="text-base font-medium">Name your authenticator</h2>
        </div>
        <form
          noValidate
          onSubmit={handleSubmit(onInitSubmit, toastInvalidForm)}
          className="flex flex-col gap-5"
        >
          {step1Error ? (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden="true" />
              <AlertDescription>{step1Error}</AlertDescription>
            </Alert>
          ) : null}
          <FieldGroup className="**:data-[slot=field-content]:@md/field-group:min-w-48">
            <Controller
              name="device_name"
              control={control}
              rules={{
                validate: (value) => {
                  if (!value) {
                    return mfaDeviceNameRequiredMessage();
                  }
                  return isValidMfaDeviceName(value)
                    ? true
                    : mfaDeviceNameValidationMessage();
                },
              }}
              render={({ field, fieldState }) => (
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="mfa-setup-device-name">
                      <span>
                        Authenticator name
                        <span
                          aria-hidden="true"
                          className="ml-0.5 text-xs font-normal text-destructive"
                        >
                          *
                        </span>
                      </span>
                    </FieldLabel>
                    <FieldDescription>
                      Shown at every sign-in, so name it after the device.
                    </FieldDescription>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <Input
                      {...field}
                      id="mfa-setup-device-name"
                      type="text"
                      placeholder="Phone"
                      maxLength={MFA_DEVICE_NAME_MAX_LENGTH}
                      autoComplete="off"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
                </Field>
              )}
            />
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
                    <FieldLabel htmlFor="mfa-setup-password">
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
                    <FieldDescription>Confirms it&apos;s you.</FieldDescription>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <PasswordInput
                      {...field}
                      id="mfa-setup-password"
                      placeholder="Enter your password"
                      autoComplete="current-password"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
                </Field>
              )}
            />
          </FieldGroup>
          <div className="flex flex-wrap justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={isInitializing}
              onClick={handleCancelSetup}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isInitializing}>
              {isInitializing ? (
                <Spinner data-icon="inline-start" aria-hidden="true" />
              ) : null}
              Continue
            </Button>
          </div>
        </form>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-5">
      <Alert>
        <InfoIcon aria-hidden="true" />
        <AlertTitle>Before you turn it on</AlertTitle>
        <AlertDescription>
          Every sign-in will ask for your password and a code from your
          authenticator app. If you lose that app, you&apos;ll need a recovery
          code to get back in.
        </AlertDescription>
      </Alert>
      <div className="flex justify-end">
        <Button
          type="button"
          onClick={() => {
            setStep1Error(null);
            setStep("details");
          }}
        >
          Set up two-factor authentication
        </Button>
      </div>
    </div>
  );
}
