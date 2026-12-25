import type { Metadata } from "next";
import { SignUpInitPage } from "@/features/auth/sign-up/init-page";

export const metadata: Metadata = {
  title: "Create your account — Trimium",
  description: "Create a new Trimium account.",
};

export default function Page() {
  return <SignUpInitPage />;
}
