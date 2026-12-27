import { config } from "@/config/env";
import { BrandMark } from "./brand-mark";

export function AuthHeader() {
  return (
    <header className="w-full px-6 pt-6">
      <div className="mx-auto flex w-full max-w-6xl items-center">
        <BrandMark
          href={config.frontendLanderUrl}
          label="Trimium website"
          size="sm"
        />
      </div>
    </header>
  );
}
