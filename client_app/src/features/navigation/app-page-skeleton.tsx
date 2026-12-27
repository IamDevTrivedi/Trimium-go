import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";

const SKELETON_SECTIONS = ["section-1", "section-2"] as const;

export function AppPageSkeleton() {
  return (
    <div
      className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-6 pt-20 pb-10"
      aria-hidden="true"
    >
      <div className="flex flex-col gap-2">
        <Skeleton className="h-8 w-40" />
        <Skeleton className="h-5 w-80 max-w-full" />
      </div>

      {SKELETON_SECTIONS.map((section) => (
        <Card key={section} className="w-full">
          <CardHeader>
            <Skeleton className="h-6 w-36" />
            <Skeleton className="h-4 w-64 max-w-full" />
          </CardHeader>
          <Separator />
          <CardContent className="flex flex-col gap-4">
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-9 w-3/4" />
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
