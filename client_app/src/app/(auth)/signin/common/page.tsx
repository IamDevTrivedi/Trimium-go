import type { Metadata } from "next";
import { SignInCommonPage } from "@/features/auth/sign-in/common-page";

export const metadata: Metadata = {
  title: "Sign in",
  description:
    "Enter your email and password to sign in to your Trimium account.",
};

export default function Page() {
  return <SignInCommonPage />;
}
