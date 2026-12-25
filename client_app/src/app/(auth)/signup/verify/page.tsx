import type { Metadata } from "next";
import { SignUpVerifyPage } from "@/features/auth/sign-up/verify-page";

export const metadata: Metadata = {
  title: "Verify your email — Trimium",
  description: "Verify the email address for your new Trimium account.",
};

export default async function Page({
  searchParams,
}: PageProps<"/signup/verify">) {
  const { cid: raw } = await searchParams;
  const cid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <SignUpVerifyPage cid={cid} />;
}
