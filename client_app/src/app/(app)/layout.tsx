import { AuthenticatedGuard } from "@/features/auth/authenticated-guard";
import { AppHeader } from "@/features/navigation/app-header";
import { AppPageSkeleton } from "@/features/navigation/app-page-skeleton";
import { SiteFooter } from "@/features/navigation/site-footer";

export default function AppLayout({ children }: LayoutProps<"/">) {
  return (
    <>
      <AppHeader />
      <AuthenticatedGuard fallback={<AppPageSkeleton />}>
        {children}
      </AuthenticatedGuard>
      <SiteFooter />
    </>
  );
}
