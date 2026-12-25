import type { Metadata } from "next";
import { SignUpCreatePage } from "@/features/auth/sign-up/create-page";

export const metadata: Metadata = {
  title: "Create your account — Trimium",
  description: "Finish setting up your Trimium account.",
};

export default async function Page({
  searchParams,
}: PageProps<"/signup/create">) {
  const { cid: raw } = await searchParams;
  const cid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <SignUpCreatePage cid={cid} />;
}
