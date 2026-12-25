import type { Metadata } from "next";
import { ResetPasswordCompletePage } from "@/features/auth/reset-password/complete-page";

export const metadata: Metadata = {
  title: "Choose a new password — Trimium",
  description: "Set a new password for your Trimium account.",
};

export default async function Page({
  searchParams,
}: PageProps<"/reset-password/complete">) {
  const { rid: raw } = await searchParams;
  const rid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <ResetPasswordCompletePage rid={rid} />;
}
