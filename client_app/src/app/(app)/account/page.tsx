import type { Metadata } from "next";
import { AccountPage } from "@/features/account/account-page";

export const instant = false;

export const metadata: Metadata = {
  title: "Account",
  description: "Your profile, password and sign-in security in one place.",
};

export default function Page() {
  return <AccountPage />;
}
