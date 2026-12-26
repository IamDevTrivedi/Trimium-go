"use client";

import { format } from "date-fns";
import { enGB } from "date-fns/locale";
import { AlertCircleIcon, CheckIcon, CopyIcon } from "lucide-react";
import { type ChangeEvent, useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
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
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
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
import { useCheckUsernameAvailabilityQuery } from "@/features/auth/api";
import {
  useUpdateProfileMutation,
  useUpdateProfilePhotoMutation,
} from "@/features/user/api";
import type { Profile, UpdateProfileRequest } from "@/features/user/types";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { type ApiError, toApiError } from "@/lib/api/response";
import { toast, toastInvalidForm } from "@/lib/toast";
import {
  firstNameRequiredMessage,
  firstNameValidationMessage,
  isValidName,
  lastNameRequiredMessage,
  lastNameValidationMessage,
} from "@/lib/validation/name";
import {
  ACCEPTED_PROFILE_PHOTO_TYPES,
  isAcceptedProfilePhotoType,
  MAX_PROFILE_PHOTO_BYTES,
  profilePhotoSizeMessage,
  profilePhotoTypeMessage,
} from "@/lib/validation/profile-photo";
import {
  isValidUsername,
  MAX_USERNAME_LENGTH,
  usernameRequiredMessage,
  usernameValidationMessage,
} from "@/lib/validation/username";

type ProfileFormValues = UpdateProfileRequest;

const SERVER_ERROR_MESSAGE =
  "Something went wrong on our side. Try again in a moment.";
const USERNAME_TAKEN_MESSAGE = "Username is already taken";
const COULD_NOT_UPDATE_PROFILE_TITLE = "Couldn't update your profile";
const COULD_NOT_UPDATE_PHOTO_TITLE = "Couldn't update your profile photo";
const UPLOAD_LOST_MESSAGE = "The photo didn't finish uploading. Try again.";

function formatErrorMessage(error: ApiError): string {
  return error.status !== null && error.status >= 500
    ? SERVER_ERROR_MESSAGE
    : error.message;
}

function getInitials(firstName: string, lastName: string): string {
  const first = Array.from(firstName.trim())[0] ?? "";
  const last = Array.from(lastName.trim())[0] ?? "";
  return `${first}${last}`.toUpperCase();
}

export function ProfileSection({ profile }: { profile: Profile }) {
  "use no memo";

  const [typedUsername, setTypedUsername] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [photoError, setPhotoError] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [updateProfile, { isLoading: isSaving }] = useUpdateProfileMutation();
  const [updateProfilePhoto, { isLoading: isPhotoUploading }] =
    useUpdateProfilePhotoMutation();

  const debouncedUsername = useDebouncedValue(typedUsername, 500);
  const isDebouncedValid = isValidUsername(debouncedUsername);
  const isDebouncedChanged = debouncedUsername !== profile.username;
  const availability = useCheckUsernameAvailabilityQuery(
    { username: debouncedUsername },
    { skip: !isDebouncedValid || !isDebouncedChanged },
  );

  const checked =
    debouncedUsername === typedUsername &&
    isDebouncedValid &&
    isDebouncedChanged
      ? availability
      : undefined;
  const isUsernameChecking =
    checked !== undefined && (checked.isLoading || checked.isFetching);
  const isUsernameTaken =
    checked !== undefined &&
    !isUsernameChecking &&
    !checked.isError &&
    checked.currentData?.available === false;

  const {
    control,
    handleSubmit,
    reset,
    setError,
    formState: { isDirty },
  } = useForm<ProfileFormValues>({
    mode: "onTouched",
    defaultValues: {
      first_name: profile.first_name,
      last_name: profile.last_name,
      username: profile.username,
    },
  });

  const handleFileChosen = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) {
      return;
    }

    setPhotoError(null);

    if (!isAcceptedProfilePhotoType(file.type)) {
      const description = profilePhotoTypeMessage();
      setPhotoError(description);
      toast.error({ title: COULD_NOT_UPDATE_PHOTO_TITLE, description });
      return;
    }

    if (file.size > MAX_PROFILE_PHOTO_BYTES) {
      const description = profilePhotoSizeMessage();
      setPhotoError(description);
      toast.error({ title: COULD_NOT_UPDATE_PHOTO_TITLE, description });
      return;
    }

    try {
      await updateProfilePhoto(file).unwrap();
      toast.success({
        title: "Profile photo updated",
        description: "It replaces your previous photo right away.",
      });
    } catch (error) {
      const apiError = toApiError(error);
      const message =
        apiError.message === "Upload not found" ||
        apiError.message === "Upload is not pending"
          ? UPLOAD_LOST_MESSAGE
          : formatErrorMessage(apiError);
      setPhotoError(message);
      toast.error({
        title: COULD_NOT_UPDATE_PHOTO_TITLE,
        description: message,
      });
    }
  };

  const onSubmit = async (values: ProfileFormValues) => {
    setFormError(null);

    if (isUsernameTaken) {
      setError(
        "username",
        { message: USERNAME_TAKEN_MESSAGE },
        { shouldFocus: true },
      );
      toast.error({
        title: COULD_NOT_UPDATE_PROFILE_TITLE,
        description: USERNAME_TAKEN_MESSAGE,
      });
      return;
    }

    const trimmed: UpdateProfileRequest = {
      first_name: values.first_name.trim(),
      last_name: values.last_name.trim(),
      username: values.username.trim(),
    };

    try {
      await updateProfile(trimmed).unwrap();
      reset(trimmed);
      setTypedUsername("");
      toast.success({
        title: "Profile updated",
        description: "Your name and username are saved.",
      });
    } catch (error) {
      const apiError = toApiError(error);
      const message = formatErrorMessage(apiError);
      toast.error({
        title: COULD_NOT_UPDATE_PROFILE_TITLE,
        description: message,
      });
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
      }
      setFormError(message);
    }
  };

  const handleCopyId = async () => {
    try {
      await navigator.clipboard.writeText(profile.id);
      toast.info({ title: "Account ID copied" });
    } catch (error) {
      toast.error({
        title: "Couldn't copy account ID",
        description:
          error instanceof Error
            ? error.message
            : "Clipboard access was denied.",
      });
    }
  };

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle>Profile</CardTitle>
        <CardDescription>Your photo, name and username.</CardDescription>
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <div className="flex flex-col gap-3">
          <ItemGroup>
            <Item role="listitem">
              <ItemMedia>
                <Avatar className="size-14">
                  <AvatarImage
                    src={profile.profile_photo_url || undefined}
                    alt={`Profile photo of ${profile.first_name} ${profile.last_name}`}
                  />
                  <AvatarFallback>
                    {getInitials(profile.first_name, profile.last_name)}
                  </AvatarFallback>
                </Avatar>
              </ItemMedia>
              <ItemContent>
                <ItemTitle>{`${profile.first_name} ${profile.last_name}`}</ItemTitle>
                <ItemDescription>{`@${profile.username}`}</ItemDescription>
              </ItemContent>
              <ItemActions>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={isPhotoUploading}
                  aria-describedby="account-photo-help"
                  onClick={() => fileInputRef.current?.click()}
                >
                  {isPhotoUploading ? (
                    <Spinner data-icon="inline-start" aria-hidden="true" />
                  ) : null}
                  {isPhotoUploading ? "Uploading…" : "Change photo"}
                </Button>
              </ItemActions>
            </Item>
          </ItemGroup>
          <input
            ref={fileInputRef}
            type="file"
            className="sr-only"
            tabIndex={-1}
            disabled={isPhotoUploading}
            aria-label="Upload a new profile photo"
            accept={ACCEPTED_PROFILE_PHOTO_TYPES.join(",")}
            onChange={(event) => void handleFileChosen(event)}
          />
          <div className="flex flex-col gap-1">
            <p
              id="account-photo-help"
              className="text-sm text-muted-foreground"
            >
              WebP, JPEG or PNG, up to 2 MiB.
            </p>
            <p className="text-sm text-muted-foreground">
              A new photo replaces the current one right away. The old file
              isn&apos;t deleted, so a saved link to it keeps working.
            </p>
          </div>
          {photoError ? (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden="true" />
              <AlertDescription>{photoError}</AlertDescription>
            </Alert>
          ) : null}
        </div>
        <Separator />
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
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-first-name">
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
                    <FieldDescription>
                      Letters, spaces, hyphens, and apostrophes, up to 50
                      characters.
                    </FieldDescription>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <Input
                      {...field}
                      id="account-first-name"
                      type="text"
                      placeholder="Enter your first name"
                      autoComplete="given-name"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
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
                <Field
                  orientation="responsive"
                  data-invalid={fieldState.invalid || undefined}
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-last-name">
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
                    <FieldDescription>
                      Letters, spaces, hyphens, and apostrophes, up to 50
                      characters.
                    </FieldDescription>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <Input
                      {...field}
                      id="account-last-name"
                      type="text"
                      placeholder="Enter your last name"
                      autoComplete="family-name"
                      aria-required="true"
                      aria-invalid={fieldState.invalid}
                    />
                  </div>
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
                  orientation="responsive"
                  data-invalid={
                    fieldState.invalid || isUsernameTaken || undefined
                  }
                >
                  <FieldContent>
                    <FieldLabel htmlFor="account-username">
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
                    <FieldDescription>
                      3–30 characters: letters, numbers, and underscores. Your
                      old username becomes available to anyone.
                    </FieldDescription>
                    <FieldError errors={[fieldState.error]} />
                  </FieldContent>
                  <div className="flex min-w-0 flex-1 flex-col gap-2">
                    <Input
                      {...field}
                      id="account-username"
                      type="text"
                      placeholder="Enter a username"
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
                        {formatErrorMessage(toApiError(checked.error))}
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
                      <FieldError
                        errors={[{ message: USERNAME_TAKEN_MESSAGE }]}
                      />
                    ) : null}
                  </div>
                </Field>
              )}
            />
          </FieldGroup>
          {isDirty ? (
            <div className="flex flex-col gap-3">
              <p className="text-sm text-muted-foreground">
                Saving changes your name and username everywhere. You stay
                signed in on all devices.
              </p>
              <div className="flex justify-end gap-2">
                <Button
                  type="button"
                  variant="outline"
                  disabled={isSaving}
                  onClick={() => {
                    reset({
                      first_name: profile.first_name,
                      last_name: profile.last_name,
                      username: profile.username,
                    });
                    setTypedUsername("");
                    setFormError(null);
                  }}
                >
                  Cancel
                </Button>
                <Button type="submit" disabled={isSaving || isUsernameTaken}>
                  {isSaving ? (
                    <Spinner data-icon="inline-start" aria-hidden="true" />
                  ) : null}
                  Update profile
                </Button>
              </div>
            </div>
          ) : null}
        </form>
        <Separator />
        <div className="flex flex-col gap-1">
          <dl className="flex items-center justify-between gap-4 py-1">
            <dt className="shrink-0 whitespace-nowrap text-sm text-muted-foreground">
              Email
            </dt>
            <dd className="flex min-w-0 items-center gap-1.5 text-sm">
              <span className="truncate">{profile.email}</span>
            </dd>
          </dl>
          <Separator />
          <dl className="flex items-center justify-between gap-4 py-1">
            <dt className="shrink-0 whitespace-nowrap text-sm text-muted-foreground">
              Account ID
            </dt>
            <dd className="flex min-w-0 items-center gap-1.5 text-sm">
              <span className="truncate font-mono">{profile.id}</span>
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                aria-label="Copy account ID"
                onClick={() => void handleCopyId()}
              >
                <CopyIcon aria-hidden="true" />
              </Button>
            </dd>
          </dl>
          <Separator />
          <dl className="flex items-center justify-between gap-4 py-1">
            <dt className="shrink-0 whitespace-nowrap text-sm text-muted-foreground">
              Created
            </dt>
            <dd className="flex min-w-0 items-center gap-1.5 text-sm">
              {format(new Date(profile.created_at), "d MMM yyyy", {
                locale: enGB,
              })}
            </dd>
          </dl>
          <Separator />
          <dl className="flex items-center justify-between gap-4 py-1">
            <dt className="shrink-0 whitespace-nowrap text-sm text-muted-foreground">
              Last updated
            </dt>
            <dd className="flex min-w-0 items-center gap-1.5 text-sm">
              {format(new Date(profile.updated_at), "d MMM yyyy", {
                locale: enGB,
              })}
            </dd>
          </dl>
        </div>
      </CardContent>
    </Card>
  );
}
