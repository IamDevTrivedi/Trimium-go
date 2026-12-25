import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { SignUpVerifyPage } from "@/features/auth/sign-up/verify-page";

export const metadata: Metadata = {
  title: "Verify your email — Trimium",
  description: "Verify the email address for your new Trimium account.",
};

export default function Page({ searchParams }: PageProps<"/signup/verify">) {
  return (
    <Suspense fallback={<AuthCardSkeleton />}>
      <SignUpVerifyContent searchParams={searchParams} />
    </Suspense>
  );
}

async function SignUpVerifyContent({
  searchParams,
}: {
  searchParams: PageProps<"/signup/verify">["searchParams"];
}) {
  const { cid: raw } = await searchParams;
  const cid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <SignUpVerifyPage cid={cid} />;
}
