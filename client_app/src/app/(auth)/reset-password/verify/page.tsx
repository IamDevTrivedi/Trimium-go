import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { ResetPasswordVerifyPage } from "@/features/auth/reset-password/verify-page";

export const metadata: Metadata = {
  title: "Verify reset link — Trimium",
  description: "Verify the password reset link for your Trimium account.",
};

export default function Page({
  searchParams,
}: PageProps<"/reset-password/verify">) {
  return (
    <Suspense fallback={<AuthCardSkeleton />}>
      <ResetPasswordVerifyContent searchParams={searchParams} />
    </Suspense>
  );
}

async function ResetPasswordVerifyContent({
  searchParams,
}: {
  searchParams: PageProps<"/reset-password/verify">["searchParams"];
}) {
  const { rid: raw } = await searchParams;
  const rid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <ResetPasswordVerifyPage rid={rid} />;
}
