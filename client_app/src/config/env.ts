function requireHttpUrl(name: string, value: string | undefined): string {
  const trimmed = value?.trim();
  if (!trimmed) {
    throw new Error(`Missing required environment variable: ${name}`);
  }

  let parsed: URL;
  try {
    parsed = new URL(trimmed);
  } catch {
    throw new Error(`Invalid URL for environment variable ${name}: ${trimmed}`);
  }

  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error(
      `Environment variable ${name} must use http or https protocol, got ${parsed.protocol}`,
    );
  }

  return trimmed;
}

export const config = Object.freeze({
  frontendAppUrl: requireHttpUrl(
    "NEXT_PUBLIC_FRONTEND_APP_URL",
    process.env.NEXT_PUBLIC_FRONTEND_APP_URL,
  ),
  frontendLanderUrl: requireHttpUrl(
    "NEXT_PUBLIC_FRONTEND_LANDER_URL",
    process.env.NEXT_PUBLIC_FRONTEND_LANDER_URL,
  ),
  backendUrl: requireHttpUrl(
    "NEXT_PUBLIC_BACKEND_API_URL",
    process.env.NEXT_PUBLIC_BACKEND_API_URL,
  ),
});
