import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthCardSkeleton } from "@/components/auth-card";
import { SignUpCreatePage } from "@/features/auth/sign-up/create-page";

export const metadata: Metadata = {
  title: "Create your account — Trimium",
  description: "Finish setting up your Trimium account.",
};

export default function Page({ searchParams }: PageProps<"/signup/create">) {
  return (
    <Suspense fallback={<AuthCardSkeleton />}>
      <SignUpCreateContent searchParams={searchParams} />
    </Suspense>
  );
}

async function SignUpCreateContent({
  searchParams,
}: {
  searchParams: PageProps<"/signup/create">["searchParams"];
}) {
  const { cid: raw } = await searchParams;
  const cid = typeof raw === "string" ? raw : (raw?.[0] ?? "");
  return <SignUpCreatePage cid={cid} />;
}
