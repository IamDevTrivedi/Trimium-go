export type SignInFlow = "ACCESS_GRANTED" | "SHOW_MFA_PAGE";

export type SignInRequest = { email: string; password: string };

export type SignInResponse = {
  device_name?: string;
  flow: SignInFlow;
  access_token?: string;
};

export type SignInWithMfaRequest = SignInRequest & { code: string };

export type SignOutEmailRequest = { signature: string };

export type SignUpInitRequest = { email: string };

export type SignUpVerifyRequest = { cid: string };

export type CreateUserRequest = {
  first_name: string;
  last_name: string;
  username: string;
  cid: string;
  password: string;
};

export type CheckUsernameAvailabilityRequest = { username: string };

export type CheckUsernameAvailabilityResponse = {
  username: string;
  available: boolean;
};

export type ResetPasswordInitRequest = { email: string };

export type ResetPasswordVerifyRequest = { rid: string };

export type ResetPasswordCompleteRequest = { rid: string; password: string };

export type MfaForgotRequest = {
  email: string;
  password: string;
  recovery_code: string;
};
