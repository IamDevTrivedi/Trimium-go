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

export type ChangePasswordRequest = {
  current_password: string;
  new_password: string;
};

export type SignOutOthersResponse = { signed_out: number };

export type SignOutSessionRequest = { session_id: string };

export type GetSessionsRequest = { page: number; limit: number };

export type Session = {
  id: string;
  useragent: string;
  ip: string;
  geolocation: string;
  created_at: number;
  last_active_at: number;
  abs_expiry: number;
  revoked_at: number | null;
  revoked_reason: string | null;
  current: boolean;
};

export type SessionsPagination = {
  page: number;
  limit: number;
  total_items: number;
  total_pages: number;
  has_next_page: boolean;
  has_prev_page: boolean;
};

export type SessionsResponse = {
  active_sessions: Session[];
  previous_sessions: Session[];
  pagination: SessionsPagination;
};

export type MfaInitRequest = { device_name: string; password: string };

export type MfaInitResponse = { secret: string; url: string };

export type MfaVerifyRequest = { code: string };

export type MfaVerifyResponse = { recovery_codes: string[] };

export type MfaOffRequest = { code: string; password: string };

export type MfaOffResponse = { turned_off: boolean };

export type MfaStateResponse = { mfa_enabled: boolean; device_name?: string };
