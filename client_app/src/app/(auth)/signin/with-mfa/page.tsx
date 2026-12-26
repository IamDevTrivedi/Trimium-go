import type { Metadata } from "next";
import { SignInWithMfaPage } from "@/features/auth/sign-in/with-mfa-page";

export const metadata: Metadata = {
  title: "Verify your sign-in",
  description:
    "Enter the 6-digit code from your authenticator app to finish signing in to your Trimium account.",
};

export default function Page() {
  return <SignInWithMfaPage />;
}
