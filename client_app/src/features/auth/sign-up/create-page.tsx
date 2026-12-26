"use client";

import { AlertCircleIcon, CheckIcon } from "lucide-react";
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
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import {
  useCheckUsernameAvailabilityQuery,
  useCreateUserMutation,
} from "@/features/auth/api";
import {
  forgetVerifiedId,
  useVerifiedId,
  VERIFIED_ID_KEYS,
} from "@/features/auth/verified-id";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { toApiError } from "@/lib/api/response";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  firstNameRequiredMessage,
  firstNameValidationMessage,
  isValidName,
  lastNameRequiredMessage,
  lastNameValidationMessage,
} from "@/lib/validation/name";
import {
  isValidPassword,
  passwordRequiredMessage,
  passwordValidationMessage,
} from "@/lib/validation/password";
import {
  isValidUsername,
  MAX_USERNAME_LENGTH,
  usernameRequiredMessage,
  usernameValidationMessage,
} from "@/lib/validation/username";

type SignUpCreateFormValues = {
  first_name: string;
  last_name: string;
  username: string;
  password: string;
};

type FormErrorState = {
  message: string;
  showDifferentEmailLink: boolean;
};

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const USERNAME_TAKEN_MESSAGE = "Username is already taken";
const COULD_NOT_CREATE_TITLE = "Couldn't create your account";

export function SignUpCreatePage({ cid }: { cid: string }) {
  "use no memo";

  const router = useRouter();
  const isVerified = useVerifiedId(VERIFIED_ID_KEYS.signUpCreate, cid);

  useEffect(() => {
    if (isVerified === false) {
      toast.warning({
        title: "Verify your email first",
        description:
          "Request a verification link, then open it to create your account.",
      });
      router.replace("/signup/init");
    }
  }, [isVerified, router]);

  const [expired, setExpired] = useState(false);
  const [formError, setFormError] = useState<FormErrorState | null>(null);
  const [typedUsername, setTypedUsername] = useState("");
  const [passwordValue, setPasswordValue] = useState("");
  const [createUser, { isLoading }] = useCreateUserMutation();

  const debouncedUsername = useDebouncedValue(typedUsername, 500);
  const isDebouncedValid = isValidUsername(debouncedUsername);
  const availability = useCheckUsernameAvailabilityQuery(
    { username: debouncedUsername },
    { skip: cid === "" || expired || !isDebouncedValid },
  );

  const checked =
    debouncedUsername === typedUsername && isDebouncedValid
      ? availability
      : undefined;
  const isUsernameChecking =
    checked !== undefined && (checked.isLoading || checked.isFetching);
  const isUsernameTaken =
    checked !== undefined &&
    !isUsernameChecking &&
    !checked.isError &&
    checked.currentData?.available === false;

  const { control, handleSubmit, setError } = useForm<SignUpCreateFormValues>({
    mode: "onTouched",
    defaultValues: {
      first_name: "",
      last_name: "",
      username: "",
      password: "",
    },
  });

  const onSubmit = async (values: SignUpCreateFormValues) => {
    setFormError(null);

    if (isUsernameTaken) {
      setError(
        "username",
        { message: USERNAME_TAKEN_MESSAGE },
        { shouldFocus: true },
      );
      toast.error({
        title: COULD_NOT_CREATE_TITLE,
        description: USERNAME_TAKEN_MESSAGE,
      });
      return;
    }

    try {
      await createUser({
        cid,
        first_name: values.first_name.trim(),
        last_name: values.last_name.trim(),
        username: values.username.trim(),
        password: values.password,
      }).unwrap();
      toast.success({
        title: "Account created",
        description: "Sign in to get started.",
      });
      forgetVerifiedId(VERIFIED_ID_KEYS.signUpCreate);
      router.replace("/signin/common");
    } catch (error) {
      const apiError = toApiError(error);
      const message =
        apiError.status !== null && apiError.status >= 500
          ? SERVER_ERROR_MESSAGE
          : apiError.message;
      toast.error({ title: COULD_NOT_CREATE_TITLE, description: message });
      if (
        apiError.status === 400 &&
        apiError.message === "Verification is invalid or expired"
      ) {
        setExpired(true);
        return;
      }
      if (
        apiError.status === 409 &&
        apiError.message === "Email is already registered"
      ) {
        setFormError({
          message: apiError.message,
          showDifferentEmailLink: true,
        });
        return;
      }
      if (
        apiError.status === 409 &&
        apiError.message === USERNAME_TAKEN_MESSAGE
      ) {
        setError(
          "username",
          { message: apiError.message },
          { shouldFocus: true },
        );
        return;
      }
      if (apiError.status === 400) {
        if (apiError.message === firstNameValidationMessage()) {
          setError(
            "first_name",
            { message: apiError.message },
            { shouldFocus: true },
          );
          return;
        }
        if (apiError.message === lastNameValidationMessage()) {
          setError(
            "last_name",
            { message: apiError.message },
            { shouldFocus: true },
          );
          return;
        }
        if (apiError.message === usernameValidationMessage()) {
          setError(
            "username",
            { message: apiError.message },
            { shouldFocus: true },
          );
          return;
        }
        if (apiError.message === passwordValidationMessage()) {
          setError(
            "password",
            { message: apiError.message },
            { shouldFocus: true },
          );
          return;
        }
      }
      setFormError({ message, showDifferentEmailLink: false });
    }
  };

  if (isVerified !== true) {
    return <AuthCardSkeleton />;
  }

  if (expired) {
    return (
      <AuthCard
        title="This verification link can't be used"
        description="It may have expired or already been used. Request a new verification link to continue."
        footer="Verification links expire 10 minutes after you open the link in your email."
      >
        <Button
          size="lg"
          className="w-full"
          nativeButton={false}
          render={<Link href="/signup/init" />}
        >
          Request a new verification link
        </Button>
      </AuthCard>
    );
  }

  return (
    <AuthCard
      title="Finish creating your account"
      description="Add your name, username, and password to finish up."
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
            <AlertDescription>
              {formError.message}
              {formError.showDifferentEmailLink ? (
                <>
                  {" "}
                  <Link
                    href="/signup/init"
                    className="underline underline-offset-4"
                  >
                    Use a different email address
                  </Link>
                </>
              ) : null}
            </AlertDescription>
          </Alert>
        ) : null}
        <FieldGroup>
          <Controller
            name="first_name"
            control={control}
            rules={{
              validate: (value) => {
                const trimmed = value.trim();
                if (!trimmed) {
                  return firstNameRequiredMessage();
                }
                return isValidName(trimmed)
                  ? true
                  : firstNameValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="sign-up-create-first-name">
                  <span>
                    First name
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
                  id="sign-up-create-first-name"
                  type="text"
                  placeholder="Enter your first name"
                  autoComplete="given-name"
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Letters, spaces, hyphens, and apostrophes, up to 50
                  characters.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
          <Controller
            name="last_name"
            control={control}
            rules={{
              validate: (value) => {
                const trimmed = value.trim();
                if (!trimmed) {
                  return lastNameRequiredMessage();
                }
                return isValidName(trimmed)
                  ? true
                  : lastNameValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="sign-up-create-last-name">
                  <span>
                    Last name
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
                  id="sign-up-create-last-name"
                  type="text"
                  placeholder="Enter your last name"
                  autoComplete="family-name"
                  aria-required="true"
                  aria-invalid={fieldState.invalid}
                />
                <FieldDescription>
                  Letters, spaces, hyphens, and apostrophes, up to 50
                  characters.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
              </Field>
            )}
          />
          <Controller
            name="username"
            control={control}
            rules={{
              validate: (value) => {
                const trimmed = value.trim();
                if (!trimmed) {
                  return usernameRequiredMessage();
                }
                return isValidUsername(trimmed)
                  ? true
                  : usernameValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field
                data-invalid={
                  fieldState.invalid || isUsernameTaken || undefined
                }
              >
                <FieldLabel htmlFor="sign-up-create-username">
                  <span>
                    Username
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
                  id="sign-up-create-username"
                  type="text"
                  placeholder="Choose a username"
                  autoComplete="username"
                  autoCapitalize="none"
                  spellCheck={false}
                  maxLength={MAX_USERNAME_LENGTH}
                  aria-required="true"
                  aria-invalid={fieldState.invalid || isUsernameTaken}
                  onChange={(event) => {
                    field.onChange(event);
                    setTypedUsername(event.target.value.trim());
                  }}
                />
                <FieldDescription>
                  3–30 characters: letters, numbers, and underscores.
                </FieldDescription>
                <FieldError errors={[fieldState.error]} />
                {isUsernameChecking ? (
                  <p
                    className="flex items-center gap-1.5 text-xs text-muted-foreground"
                    aria-live="polite"
                  >
                    <Spinner className="size-3.5" aria-hidden="true" />
                    Checking availability…
                  </p>
                ) : checked?.isError ? (
                  <output className="text-xs text-destructive">
                    {toApiError(checked.error).message}
                  </output>
                ) : checked?.currentData?.available === true &&
                  !fieldState.invalid ? (
                  <span
                    className="flex items-center gap-1.5 text-xs text-foreground"
                    aria-live="polite"
                  >
                    <CheckIcon
                      className="size-3.5 shrink-0"
                      aria-hidden="true"
                    />
                    Username is available
                  </span>
                ) : isUsernameTaken &&
                  fieldState.error?.message !== USERNAME_TAKEN_MESSAGE ? (
                  <FieldError errors={[{ message: USERNAME_TAKEN_MESSAGE }]} />
                ) : null}
              </Field>
            )}
          />
          <Controller
            name="password"
            control={control}
            rules={{
              validate: (value) => {
                if (!value) {
                  return passwordRequiredMessage();
                }
                return isValidPassword(value)
                  ? true
                  : passwordValidationMessage();
              },
            }}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid || undefined}>
                <FieldLabel htmlFor="sign-up-create-password">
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
                  id="sign-up-create-password"
                  placeholder="Create a password"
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
        <Button
          type="submit"
          size="lg"
          className="w-full"
          disabled={isLoading || isUsernameTaken}
        >
          {isLoading ? <Spinner data-icon="inline-start" /> : null}
          Create account
        </Button>
      </form>
    </AuthCard>
  );
}
