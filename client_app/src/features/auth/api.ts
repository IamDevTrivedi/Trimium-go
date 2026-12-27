import { api } from "@/lib/api/rtk-query";
import type {
  ChangePasswordRequest,
  CheckUsernameAvailabilityRequest,
  CheckUsernameAvailabilityResponse,
  CreateUserRequest,
  GetSessionsRequest,
  MfaForgotRequest,
  MfaInitRequest,
  MfaInitResponse,
  MfaOffRequest,
  MfaOffResponse,
  MfaStateResponse,
  MfaVerifyRequest,
  MfaVerifyResponse,
  ResetPasswordCompleteRequest,
  ResetPasswordInitRequest,
  ResetPasswordVerifyRequest,
  SessionsResponse,
  SignInRequest,
  SignInResponse,
  SignInWithMfaRequest,
  SignOutEmailRequest,
  SignOutOthersResponse,
  SignOutSessionRequest,
  SignUpInitRequest,
  SignUpVerifyRequest,
} from "./types";

export const authApi = api
  .enhanceEndpoints({ addTagTypes: ["Sessions", "Profile", "MfaState"] })
  .injectEndpoints({
    endpoints: (build) => ({
      signIn: build.mutation<SignInResponse, SignInRequest>({
        query: (data) => ({ url: "/auth/signin/common", method: "POST", data }),
      }),
      signInWithMfa: build.mutation<SignInResponse, SignInWithMfaRequest>({
        query: (data) => ({
          url: "/auth/signin/with-mfa",
          method: "POST",
          data,
        }),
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
      resetPasswordComplete: build.mutation<null, ResetPasswordCompleteRequest>(
        {
          query: (data) => ({
            url: "/auth/reset-password/complete",
            method: "POST",
            data,
          }),
        },
      ),
      mfaForgot: build.mutation<null, MfaForgotRequest>({
        query: (data) => ({ url: "/auth/mfa/forgot", method: "POST", data }),
      }),
      mfaInit: build.mutation<MfaInitResponse, MfaInitRequest>({
        query: (data) => ({ url: "/auth/mfa/init", method: "POST", data }),
      }),
      mfaVerify: build.mutation<MfaVerifyResponse, MfaVerifyRequest>({
        query: (data) => ({ url: "/auth/mfa/verify", method: "POST", data }),
      }),
      mfaOff: build.mutation<MfaOffResponse, MfaOffRequest>({
        query: (data) => ({ url: "/auth/mfa/off", method: "POST", data }),
        invalidatesTags: ["MfaState"],
      }),
      changePassword: build.mutation<null, ChangePasswordRequest>({
        query: (data) => ({
          url: "/auth/change-password",
          method: "POST",
          data,
        }),
        invalidatesTags: ["Sessions", "Profile"],
      }),
      signOutOthers: build.mutation<SignOutOthersResponse, void>({
        query: () => ({ url: "/auth/signout/others", method: "POST" }),
        invalidatesTags: ["Sessions"],
      }),
      signOutSession: build.mutation<null, SignOutSessionRequest>({
        query: (data) => ({
          url: "/auth/signout/session",
          method: "POST",
          data,
        }),
        invalidatesTags: ["Sessions"],
      }),
      getSessions: build.query<SessionsResponse, GetSessionsRequest>({
        query: (params) => ({ url: "/auth/sessions", method: "GET", params }),
        providesTags: ["Sessions"],
      }),
      getMfaState: build.query<MfaStateResponse, void>({
        query: () => ({ url: "/auth/mfa/state" }),
        providesTags: ["MfaState"],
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
  useMfaInitMutation,
  useMfaVerifyMutation,
  useMfaOffMutation,
  useChangePasswordMutation,
  useSignOutOthersMutation,
  useSignOutSessionMutation,
  useGetSessionsQuery,
  useGetMfaStateQuery,
} = authApi;
