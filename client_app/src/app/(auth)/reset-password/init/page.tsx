import type { Metadata } from "next";
import { ResetPasswordInitPage } from "@/features/auth/reset-password/init-page";

export const metadata: Metadata = {
  title: "Reset your password — Trimium",
  description: "Request a password reset link for your Trimium account.",
};

export default function Page() {
  return <ResetPasswordInitPage />;
}
