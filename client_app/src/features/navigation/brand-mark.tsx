import Image from "next/image";
import Link from "next/link";
import { cn } from "@/lib/utils";

export function BrandMark({
  href,
  label,
  size = "default",
}: {
  href: string;
  label: string;
  size?: "default" | "sm";
}) {
  const iconSize = size === "sm" ? 16 : 20;

  return (
    <Link
      href={href}
      aria-label={label}
      className={cn(
        "flex shrink-0 items-center justify-center rounded-xl border border-border bg-card shadow-xs transition-transform duration-200 hover:scale-105 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
        size === "sm" ? "size-9" : "size-10",
      )}
    >
      <Image
        src="/brand/brand-logo.svg"
        alt="Trimium"
        width={iconSize}
        height={iconSize}
        preload
      />
    </Link>
  );
}
