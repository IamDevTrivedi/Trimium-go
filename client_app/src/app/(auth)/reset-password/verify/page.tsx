import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { ResetPasswordVerifyPage } from "@/features/auth/reset-password/verify-page";

export const metadata: Metadata = {
  title: "Verify your reset link",
  description:
    "Confirm your password reset link so you can set a new password for your Trimium account.",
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
