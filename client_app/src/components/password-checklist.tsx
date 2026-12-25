import { CheckIcon, CircleIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import { PASSWORD_REQUIREMENTS } from "@/lib/validation/password";

export function PasswordChecklist({ password }: { password: string }) {
  return (
    <ul
      className="flex flex-col gap-1.5 text-xs"
      aria-label="Password requirements"
    >
      {PASSWORD_REQUIREMENTS.map((rule) => {
        const met = rule.met(password);
        return (
          <li
            key={rule.id}
            className={cn(
              "flex items-center gap-2 transition-colors",
              met ? "text-foreground" : "text-muted-foreground",
            )}
          >
            {met ? (
              <CheckIcon className="size-3.5 shrink-0" aria-hidden="true" />
            ) : (
              <CircleIcon className="size-3.5 shrink-0" aria-hidden="true" />
            )}
            <span>{rule.label}</span>
            <span className="sr-only">{met ? " (met)" : " (not met)"}</span>
          </li>
        );
      })}
    </ul>
  );
}
