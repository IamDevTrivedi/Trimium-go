import type { Metadata } from "next";
import { Suspense } from "react";
import { ManageSessionsPage } from "@/features/account/manage-sessions-page";
import { ManageSessionsPageSkeleton } from "@/features/account/manage-sessions-page-skeleton";
import { parseManageSessionsQuery } from "@/features/account/manage-sessions-query";

export const instant = false;

export const metadata: Metadata = {
  title: "Manage sessions",
  description:
    "See each device and when it was last active, and sign out the ones you don't recognise.",
};

export default function Page({
  searchParams,
}: PageProps<"/account/manage-sessions">) {
  return (
    <Suspense fallback={<ManageSessionsPageSkeleton />}>
      <ManageSessionsPageContent searchParams={searchParams} />
    </Suspense>
  );
}

async function ManageSessionsPageContent({
  searchParams,
}: {
  searchParams: PageProps<"/account/manage-sessions">["searchParams"];
}) {
  const { page, limit } = parseManageSessionsQuery(await searchParams);
  return <ManageSessionsPage page={page} limit={limit} />;
}
