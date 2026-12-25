export type SignInFlow = "ACCESS_GRANTED" | "SHOW_MFA_PAGE";

export type SignInRequest = { email: string; password: string };

export type SignInResponse = {
  device_name?: string;
  flow: SignInFlow;
  access_token?: string;
};

export type SignInWithMfaRequest = SignInRequest & { code: string };
