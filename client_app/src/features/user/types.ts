export type Profile = {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  username: string;
  profile_photo_id: string;
  profile_photo_url: string;
  created_at: number;
  updated_at: number;
};

export type UpdateProfileRequest = Pick<
  Profile,
  "first_name" | "last_name" | "username"
>;

export type CreateProfilePhotoUploadUrlRequest = { content_type: string };

export type CreateProfilePhotoUploadUrlResponse = {
  url: string;
  upload_id: string;
};
