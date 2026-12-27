"use client";

import { SearchIcon } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Kbd } from "@/components/ui/kbd";
import { WORKSPACES_ROUTE } from "@/features/auth/sign-in/routes";
import { AccountMenu } from "./account-menu";
import { BrandTile } from "./brand-mark";
import { CommandMenu } from "./command-menu";
import { useCommandMenuShortcut } from "./command-menu-shortcut";

export function AppHeader() {
  const [commandOpen, setCommandOpen] = useState(false);
  const [isApple, setIsApple] = useState(false);

  useEffect(() => {
    setIsApple(
      /Mac|iPhone|iPad|iPod/i.test(navigator.platform || navigator.userAgent),
    );
  }, []);

  const handleOpenCommandMenu = useCallback(() => {
    setCommandOpen(true);
  }, []);

  useCommandMenuShortcut(handleOpenCommandMenu);

  return (
    <>
      <header className="sticky top-3 z-40 px-4 sm:px-6">
        <div className="mx-auto flex h-12 w-full max-w-6xl items-center gap-3 rounded-2xl border bg-background/80 px-1.5 shadow-xs backdrop-blur-md">
          <Link
            href={WORKSPACES_ROUTE}
            aria-label="Trimium — Workspaces"
            className="flex min-w-0 items-center gap-2.5 rounded-xl transition-opacity hover:opacity-80 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
          >
            <BrandTile />
            <span className="truncate text-sm font-medium text-foreground">
              Trimium
            </span>
          </Link>
          <div className="ml-auto flex items-center gap-1.5">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              aria-label="Open search"
              onClick={handleOpenCommandMenu}
            >
              <SearchIcon data-icon="inline-start" aria-hidden="true" />
              <span className="hidden sm:inline">Search</span>
              <Kbd className="hidden sm:inline-flex">
                {isApple ? "⌘ K" : "Ctrl K"}
              </Kbd>
            </Button>
            <AccountMenu />
          </div>
        </div>
      </header>
      <CommandMenu open={commandOpen} onOpenChange={setCommandOpen} />
    </>
  );
}
