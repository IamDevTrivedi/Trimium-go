import { api } from "@/lib/api/rtk-query";
import type {
  CheckUsernameAvailabilityRequest,
  CheckUsernameAvailabilityResponse,
  CreateUserRequest,
  MfaForgotRequest,
  ResetPasswordCompleteRequest,
  ResetPasswordInitRequest,
  ResetPasswordVerifyRequest,
  SignInRequest,
  SignInResponse,
  SignInWithMfaRequest,
  SignOutEmailRequest,
  SignUpInitRequest,
  SignUpVerifyRequest,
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
    signOutEmail: build.mutation<null, SignOutEmailRequest>({
      query: (data) => ({ url: "/auth/signout/email", method: "POST", data }),
    }),
    signUpInit: build.mutation<null, SignUpInitRequest>({
      query: (data) => ({ url: "/auth/signup/init", method: "POST", data }),
    }),
    signUpVerify: build.query<null, SignUpVerifyRequest>({
      query: (data) => ({ url: "/auth/signup/verify", method: "POST", data }),
    }),
    createUser: build.mutation<null, CreateUserRequest>({
      query: (data) => ({ url: "/auth/signup/create", method: "POST", data }),
    }),
    checkUsernameAvailability: build.query<
      CheckUsernameAvailabilityResponse,
      CheckUsernameAvailabilityRequest
    >({
      query: (params) => ({
        url: "/auth/signup/username-availability",
        method: "GET",
        params,
      }),
    }),
    resetPasswordInit: build.mutation<null, ResetPasswordInitRequest>({
      query: (data) => ({
        url: "/auth/reset-password/init",
        method: "POST",
        data,
      }),
    }),
    resetPasswordVerify: build.query<null, ResetPasswordVerifyRequest>({
      query: (data) => ({
        url: "/auth/reset-password/verify",
        method: "POST",
        data,
      }),
    }),
    resetPasswordComplete: build.mutation<null, ResetPasswordCompleteRequest>({
      query: (data) => ({
        url: "/auth/reset-password/complete",
        method: "POST",
        data,
      }),
    }),
    mfaForgot: build.mutation<null, MfaForgotRequest>({
      query: (data) => ({ url: "/auth/mfa/forgot", method: "POST", data }),
    }),
  }),
});

export const {
  useSignInMutation,
  useSignInWithMfaMutation,
  useSignOutEmailMutation,
  useSignOutMutation,
  useSignUpInitMutation,
  useSignUpVerifyQuery,
  useCreateUserMutation,
  useCheckUsernameAvailabilityQuery,
  useResetPasswordInitMutation,
  useResetPasswordVerifyQuery,
  useResetPasswordCompleteMutation,
  useMfaForgotMutation,
} = authApi;
