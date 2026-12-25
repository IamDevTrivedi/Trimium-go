import type { Metadata } from "next";
import { SignInWithMfaPage } from "@/features/auth/sign-in/with-mfa-page";

export const metadata: Metadata = {
  title: "Two-factor authentication — Trimium",
  description:
    "Enter the code from your authenticator app to finish signing in.",
};

export default function Page() {
  return <SignInWithMfaPage />;
}
