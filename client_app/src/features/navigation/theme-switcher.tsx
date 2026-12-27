"use client";

import { MonitorIcon, MoonStarIcon, SunIcon } from "lucide-react";
import { useTheme } from "next-themes";
import { useEffect, useState } from "react";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";

const THEME_OPTIONS = [
  { value: "system", label: "System theme", icon: MonitorIcon },
  { value: "light", label: "Light theme", icon: SunIcon },
  { value: "dark", label: "Dark theme", icon: MoonStarIcon },
] as const;

type ThemeOption = (typeof THEME_OPTIONS)[number]["value"];

function isThemeOption(value: string): value is ThemeOption {
  return value === "system" || value === "light" || value === "dark";
}

export function ThemeSwitcher() {
  const { theme, setTheme } = useTheme();
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  const currentValue: ThemeOption[] =
    mounted && theme && isThemeOption(theme) ? [theme] : [];

  return (
    <ToggleGroup
      aria-label="Theme"
      spacing={0.5}
      value={currentValue}
      onValueChange={(next) => {
        const selected = next[0];
        if (selected && isThemeOption(selected)) {
          setTheme(selected);
        }
      }}
      className="rounded-full border border-border p-0.5 data-[size=sm]:rounded-full"
    >
      {THEME_OPTIONS.map(({ value, label, icon: Icon }) => (
        <ToggleGroupItem
          key={value}
          value={value}
          size="sm"
          aria-label={label}
          className="size-6 min-w-0 cursor-pointer rounded-full px-0 text-muted-foreground hover:bg-muted/70 hover:text-foreground aria-pressed:bg-muted aria-pressed:text-foreground"
        >
          <Icon className="size-3" aria-hidden="true" />
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
