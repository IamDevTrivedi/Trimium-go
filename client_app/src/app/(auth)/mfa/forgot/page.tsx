import type { Metadata } from "next";
import { MfaForgotPage } from "@/features/auth/mfa/forgot-page";

export const metadata: Metadata = {
  title: "Turn off two-factor authentication",
  description:
    "Enter your email address, password, and a recovery code to turn off two-factor authentication on your Trimium account.",
};

export default function Page() {
  return <MfaForgotPage />;
}
