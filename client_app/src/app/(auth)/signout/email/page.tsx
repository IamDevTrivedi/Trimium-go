import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { SignOutEmailPage } from "@/features/auth/sign-out/email-page";

export const metadata: Metadata = {
  title: "Sign out this session",
  description:
    "Confirm and end a session on your Trimium account using the link from your sign-in email.",
};

export default function Page({ searchParams }: PageProps<"/signout/email">) {
  return (
    <Suspense fallback={<AuthCardSkeleton />}>
      <SignOutEmailContent searchParams={searchParams} />
    </Suspense>
  );
}

async function SignOutEmailContent({
  searchParams,
}: {
  searchParams: PageProps<"/signout/email">["searchParams"];
}) {
  const { signature: raw } = await searchParams;
  const signature = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <SignOutEmailPage key={signature} signature={signature} />;
}
