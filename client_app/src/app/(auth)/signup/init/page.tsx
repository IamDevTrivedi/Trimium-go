import type { Metadata } from "next";
import { SignUpInitPage } from "@/features/auth/sign-up/init-page";

export const metadata: Metadata = {
  title: "Create your account",
  description:
    "Enter your email address to get a verification link for your new Trimium account.",
};

export default function Page() {
  return <SignUpInitPage />;
}
