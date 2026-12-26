import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { ResetPasswordCompletePage } from "@/features/auth/reset-password/complete-page";

export const metadata: Metadata = {
  title: "Set your new password",
  description:
    "Enter a new password to finish resetting the password for your Trimium account.",
};

export default function Page({
  searchParams,
}: PageProps<"/reset-password/complete">) {
  return (
    <Suspense fallback={<AuthCardSkeleton />}>
      <ResetPasswordCompleteContent searchParams={searchParams} />
    </Suspense>
  );
}

async function ResetPasswordCompleteContent({
  searchParams,
}: {
  searchParams: PageProps<"/reset-password/complete">["searchParams"];
}) {
  const { rid: raw } = await searchParams;
  const rid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <ResetPasswordCompletePage rid={rid} />;
}
