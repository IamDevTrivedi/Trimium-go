export type AuthBridge = {
  getAccessToken: () => string | null;
  tokenIssued: (accessToken: string) => void;
  sessionExpired: () => void;
};

export const authBridge: AuthBridge = {
  getAccessToken: () => null,
  tokenIssued: () => {},
  sessionExpired: () => {},
};

export function setAuthBridge(bridge: AuthBridge): void {
  Object.assign(authBridge, bridge);
}
