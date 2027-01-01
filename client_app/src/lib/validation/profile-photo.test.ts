import { describe, expect, it } from "vitest";
import {
  ACCEPTED_PROFILE_PHOTO_TYPES,
  isAcceptedProfilePhotoType,
  MAX_PROFILE_PHOTO_BYTES,
  profilePhotoSizeMessage,
  profilePhotoTypeMessage,
} from "@/lib/validation/profile-photo";

describe("ACCEPTED_PROFILE_PHOTO_TYPES", () => {
  it("lists exactly WebP, JPEG and PNG", () => {
    expect([...ACCEPTED_PROFILE_PHOTO_TYPES]).toEqual([
      "image/webp",
      "image/jpeg",
      "image/png",
    ]);
  });

  it("accepts every listed type as a membership check", () => {
    for (const contentType of ACCEPTED_PROFILE_PHOTO_TYPES) {
      expect(isAcceptedProfilePhotoType(contentType)).toBe(true);
    }
  });
});

describe("MAX_PROFILE_PHOTO_BYTES", () => {
  it("caps the file size at 2 MiB", () => {
    expect(MAX_PROFILE_PHOTO_BYTES).toBe(2 * 1024 * 1024);
    expect(MAX_PROFILE_PHOTO_BYTES).toBe(2_097_152);
  });
});

describe("isAcceptedProfilePhotoType", () => {
  it.each([
    { contentType: "image/webp", expected: true, note: "WebP" },
    { contentType: "image/jpeg", expected: true, note: "JPEG" },
    { contentType: "image/png", expected: true, note: "PNG" },
    { contentType: "image/gif", expected: false, note: "GIF is not accepted" },
    {
      contentType: "image/svg+xml",
      expected: false,
      note: "SVG is not accepted",
    },
    {
      contentType: "image/avif",
      expected: false,
      note: "AVIF is not accepted",
    },
    {
      contentType: "image/jpg",
      expected: false,
      note: "the file-extension spelling, not the MIME type",
    },
    {
      contentType: "IMAGE/JPEG",
      expected: false,
      note: "matching is case-sensitive",
    },
    {
      contentType: "image/jpeg ",
      expected: false,
      note: "trailing whitespace is not trimmed",
    },
    { contentType: "", expected: false, note: "empty content type" },
    { contentType: "text/plain", expected: false, note: "not an image" },
  ])('$note: "$contentType" -> $expected', ({ contentType, expected }) => {
    expect(isAcceptedProfilePhotoType(contentType)).toBe(expected);
  });
});

describe("copy", () => {
  it("returns the content-type message verbatim", () => {
    expect(profilePhotoTypeMessage()).toBe(
      "Profile photo must be a WebP, JPEG or PNG file",
    );
  });

  it("returns the size message verbatim", () => {
    expect(profilePhotoSizeMessage()).toBe(
      "Profile photo must be at most 2 MiB",
    );
  });
});
