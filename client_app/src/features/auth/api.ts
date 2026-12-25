import { api } from "@/lib/api/rtk-query";
import type {
  SignInRequest,
  SignInResponse,
  SignInWithMfaRequest,
} from "./types";

export const authApi = api.injectEndpoints({
  endpoints: (build) => ({
    signIn: build.mutation<SignInResponse, SignInRequest>({
      query: (data) => ({ url: "/auth/signin/common", method: "POST", data }),
    }),
    signInWithMfa: build.mutation<SignInResponse, SignInWithMfaRequest>({
      query: (data) => ({ url: "/auth/signin/with-mfa", method: "POST", data }),
    }),
    signOut: build.mutation<null, void>({
      query: () => ({ url: "/auth/signout/me", method: "POST" }),
    }),
  }),
});

export const {
  useSignInMutation,
  useSignInWithMfaMutation,
  useSignOutMutation,
} = authApi;
