import type { Metadata } from "next";
import { ManageMfaPage } from "@/features/account/manage-mfa-page";

export const instant = false;

export const metadata: Metadata = {
  title: "Two-factor authentication",
  description: "Ask for a code from your authenticator app at every sign-in.",
};

export default function Page() {
  return <ManageMfaPage />;
}
