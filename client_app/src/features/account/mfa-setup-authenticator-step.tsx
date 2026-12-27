"use client";

import { REGEXP_ONLY_DIGITS } from "input-otp";
import { AlertCircleIcon } from "lucide-react";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import QRCode from "react-qr-code";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  CodeBlock,
  CodeBlockActions,
  CodeBlockContent,
  CodeBlockCopyButton,
  CodeBlockHeader,
  CodeBlockTitle,
} from "@/components/ui/code-block";
import {
  Field,
  FieldContent,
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
import { toastInvalidForm } from "@/lib/toast";
import {
  isValidMfaCode,
  MFA_CODE_LENGTH,
  mfaCodeRequiredMessage,
  mfaCodeValidationMessage,
} from "@/lib/validation/mfa";

type AuthenticatorStepFormValues = {
  code: string;
};

type MfaSetupAuthenticatorStepProps = {
  url: string;
  secret: string;
  pending: boolean;
  formError: string | null;
  onVerify: (code: string) => Promise<{ codeError?: string }>;
  onBack: () => void;
};

export function MfaSetupAuthenticatorStep({
  url,
  secret,
  pending,
  formError,
  onVerify,
  onBack,
}: MfaSetupAuthenticatorStepProps) {
  "use no memo";

  const { control, handleSubmit, setError, setValue, setFocus } =
    useForm<AuthenticatorStepFormValues>({
      mode: "onTouched",
      defaultValues: { code: "" },
    });

  useEffect(() => {
    setFocus("code");
  }, [setFocus]);

  const onSubmit = async (values: AuthenticatorStepFormValues) => {
    const result = await onVerify(values.code);
    if (result.codeError) {
      setValue("code", "", { shouldValidate: false });
      setError("code", { message: result.codeError }, { shouldFocus: true });
    }
  };

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant="outline">Step 2 of 3</Badge>
        <h2 className="text-base font-medium">
          Connect your authenticator app
        </h2>
      </div>
      <div className="flex flex-col items-start gap-4 sm:flex-row">
        <div className="w-fit shrink-0 self-center rounded-lg border bg-white p-3 sm:self-start">
          <QRCode value={url} size={148} title="Authenticator setup QR code" />
        </div>
        <div className="flex w-full min-w-0 flex-1 flex-col gap-3">
          <div className="flex flex-col gap-1 text-sm">
            <p className="font-medium text-foreground">
              Scan it with your authenticator app.
            </p>
            <p className="text-muted-foreground">
              Can&apos;t scan? Type this key by hand.
            </p>
          </div>
          <CodeBlock>
            <CodeBlockHeader>
              <CodeBlockTitle>Key</CodeBlockTitle>
              <CodeBlockActions>
                <CodeBlockCopyButton value={secret} />
              </CodeBlockActions>
            </CodeBlockHeader>
            <CodeBlockContent wrap>{secret}</CodeBlockContent>
          </CodeBlock>
        </div>
      </div>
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
                  <FieldLabel htmlFor="mfa-setup-code">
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
                  <FieldDescription>
                    Enter the code your app shows now.
                  </FieldDescription>
                  <FieldError errors={[fieldState.error]} />
                </FieldContent>
                <div className="flex min-w-0 flex-1 flex-col gap-2">
                  <InputOTP
                    {...field}
                    id="mfa-setup-code"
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
            disabled={pending}
            onClick={onBack}
          >
            Back
          </Button>
          <Button type="submit" disabled={pending}>
            {pending ? (
              <Spinner data-icon="inline-start" aria-hidden="true" />
            ) : null}
            Turn on
          </Button>
        </div>
      </form>
    </div>
  );
}
