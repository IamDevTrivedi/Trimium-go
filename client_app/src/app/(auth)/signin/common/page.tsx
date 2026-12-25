import type { Metadata } from "next";
import { SignInCommonPage } from "@/features/auth/sign-in/common-page";

export const metadata: Metadata = {
  title: "Sign in — Trimium",
  description: "Sign in to your Trimium account with your email and password.",
};

export default function Page() {
  return <SignInCommonPage />;
}
