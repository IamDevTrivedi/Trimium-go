import { api } from "@/lib/api/rtk-query";
import type { Profile, UpdateProfileRequest } from "./types";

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
    }),
  });

export const { useGetProfileQuery, useUpdateProfileMutation } = userApi;
