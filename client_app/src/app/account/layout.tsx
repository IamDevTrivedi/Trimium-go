import { AccountPageSkeleton } from "@/features/account/account-page-skeleton";
import { AuthenticatedGuard } from "@/features/auth/authenticated-guard";

export default function AccountLayout({ children }: LayoutProps<"/account">) {
  return (
    <main className="flex flex-1 flex-col items-center bg-background px-6 py-10">
      <div className="flex w-full max-w-2xl flex-col gap-6">
        <AuthenticatedGuard fallback={<AccountPageSkeleton />}>
          {children}
        </AuthenticatedGuard>
      </div>
    </main>
  );
}
