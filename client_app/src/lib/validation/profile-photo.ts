export const ACCEPTED_PROFILE_PHOTO_TYPES = [
  "image/webp",
  "image/jpeg",
  "image/png",
] as const;

export type AcceptedProfilePhotoType =
  (typeof ACCEPTED_PROFILE_PHOTO_TYPES)[number];

export const MAX_PROFILE_PHOTO_BYTES = 2 * 1024 * 1024;

export function isAcceptedProfilePhotoType(
  contentType: string,
): contentType is AcceptedProfilePhotoType {
  return ACCEPTED_PROFILE_PHOTO_TYPES.includes(
    contentType as AcceptedProfilePhotoType,
  );
}

export function profilePhotoTypeMessage(): string {
  return "Profile photo must be a WebP, JPEG or PNG file";
}

export function profilePhotoSizeMessage(): string {
  return "Profile photo must be at most 2 MiB";
}
