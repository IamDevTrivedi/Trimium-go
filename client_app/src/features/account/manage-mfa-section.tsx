"use client";

import { ChevronRightIcon, ShieldCheckIcon } from "lucide-react";
import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Separator } from "@/components/ui/separator";
import { MANAGE_MFA_ROUTE } from "@/features/account/routes";
import { useGetMfaStateQuery } from "@/features/auth/api";

export function ManageMfaSection() {
  const { data: mfaState } = useGetMfaStateQuery(undefined, {
    refetchOnMountOrArgChange: true,
  });
  const mfaEnabled = mfaState?.mfa_enabled;

  const description =
    mfaEnabled === true
      ? "MFA is on. Every sign-in asks for your password and a code from your authenticator app."
      : mfaEnabled === false
        ? "MFA is off. Your password alone protects your account."
        : "Ask for a code from your authenticator app at every sign-in.";

  return (
    <Card className="w-full">
      <CardHeader>
        <CardTitle>Manage MFA</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <Separator />
      <CardContent className="flex flex-col gap-5">
        <ItemGroup>
          {/* biome-ignore lint/a11y/useSemanticElements: ItemGroup renders a div[role=list], so li would be invalid HTML nesting */}
          <div role="listitem">
            <Item render={<Link href={MANAGE_MFA_ROUTE} />}>
              <ItemMedia variant="icon">
                <ShieldCheckIcon aria-hidden="true" />
              </ItemMedia>
              <ItemContent>
                <ItemTitle>
                  Manage MFA
                  {mfaEnabled === true ? (
                    <Badge variant="default">On</Badge>
                  ) : mfaEnabled === false ? (
                    <Badge variant="outline">Off</Badge>
                  ) : null}
                </ItemTitle>
                <ItemDescription>
                  Turn MFA on or off, or set it up again if you&apos;ve lost
                  your device.
                </ItemDescription>
              </ItemContent>
              <ItemActions>
                <ChevronRightIcon
                  aria-hidden="true"
                  className="size-4 text-muted-foreground"
                />
              </ItemActions>
            </Item>
          </div>
        </ItemGroup>
        <p className="text-sm text-muted-foreground">
          {mfaEnabled === true
            ? "While MFA is on, a stolen password isn't enough to sign in to your account."
            : "Without MFA, your password alone protects your account."}
        </p>
      </CardContent>
    </Card>
  );
}
