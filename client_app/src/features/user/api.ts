import axios from "axios";
import { toApiError } from "@/lib/api/response";
import { api } from "@/lib/api/rtk-query";
import type {
  CreateProfilePhotoUploadUrlResponse,
  Profile,
  UpdateProfileRequest,
} from "./types";

export const userApi = api
  .enhanceEndpoints({ addTagTypes: ["Profile"] })
  .injectEndpoints({
    endpoints: (build) => ({
      getProfile: build.query<Profile, void>({
        query: () => ({ url: "/user/me" }),
        providesTags: ["Profile"],
      }),
      updateProfile: build.mutation<Profile, UpdateProfileRequest>({
        query: (data) => ({ url: "/user/me", method: "PATCH", data }),
        invalidatesTags: ["Profile"],
      }),
      updateProfilePhoto: build.mutation<Profile, File>({
        async queryFn(file, queryApi, _extraOptions, baseQuery) {
          const uploadUrl = await baseQuery({
            url: "/user/profile-photo/upload-url",
            method: "POST",
            data: { content_type: file.type },
          });
          if (uploadUrl.error) {
            return { error: uploadUrl.error };
          }
          const { url, upload_id } =
            uploadUrl.data as CreateProfilePhotoUploadUrlResponse;
          try {
            await axios.put(url, file, {
              headers: { "Content-Type": file.type },
              signal: queryApi.signal,
              timeout: 60_000,
            });
          } catch (error) {
            return { error: toApiError(error) };
          }
          const confirmed = await baseQuery({
            url: "/user/profile-photo/confirm",
            method: "POST",
            data: { upload_id },
          });
          if (confirmed.error) {
            return { error: confirmed.error };
          }
          return { data: confirmed.data as Profile };
        },
        invalidatesTags: ["Profile"],
      }),
    }),
  });

export const {
  useGetProfileQuery,
  useUpdateProfileMutation,
  useUpdateProfilePhotoMutation,
} = userApi;
