import type { ReactNode } from "react";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";

export function AuthCard({
  title,
  description,
  footer,
  children,
}: {
  title: string;
  description?: ReactNode;
  footer: ReactNode;
  children: ReactNode;
}) {
  return (
    <Card className="w-full max-w-md">
      <CardHeader className="justify-items-center text-center">
        <CardTitle className="text-xl text-balance">{title}</CardTitle>
        {description ? (
          <CardDescription className="text-balance">
            {description}
          </CardDescription>
        ) : null}
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">{children}</CardContent>
      <CardFooter className="justify-center border-t text-center text-xs text-muted-foreground">
        {footer}
      </CardFooter>
    </Card>
  );
}

export function AuthCardSkeleton() {
  return (
    <Card className="w-full max-w-md" aria-hidden="true">
      <CardHeader className="justify-items-center text-center">
        <Skeleton className="h-7 w-44" />
        <Skeleton className="h-5 w-64" />
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <div className="flex flex-col gap-2">
          <Skeleton className="h-4 w-20" />
          <Skeleton className="h-9 w-full rounded-3xl" />
        </div>
        <Skeleton className="h-9 w-full rounded-4xl" />
      </CardContent>
      <CardFooter className="justify-center border-t">
        <Skeleton className="h-3.5 w-48" />
      </CardFooter>
    </Card>
  );
}
