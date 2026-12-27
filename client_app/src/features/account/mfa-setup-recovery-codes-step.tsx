"use client";

import { DownloadIcon, InfoIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  CodeBlock,
  CodeBlockActions,
  CodeBlockContent,
  CodeBlockCopyButton,
  CodeBlockHeader,
  CodeBlockTitle,
} from "@/components/ui/code-block";
import { Field, FieldLabel } from "@/components/ui/field";

export function MfaSetupRecoveryCodesStep({
  codes,
  onDone,
}: {
  codes: string[];
  onDone: () => void;
}) {
  const [saved, setSaved] = useState(false);
  const checkboxRef = useRef<HTMLButtonElement>(null);
  const codesText = codes.join("\n");

  useEffect(() => {
    checkboxRef.current?.focus();
  }, []);

  function handleDownload() {
    const blob = new Blob([`${codesText}\n`], {
      type: "text/plain;charset=utf-8",
    });
    const objectUrl = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = objectUrl;
    link.download = "trimium-recovery-codes.txt";
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(objectUrl), 0);
  }

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant="outline">Step 3 of 3</Badge>
        <h2 className="text-base font-medium">Save your recovery codes</h2>
      </div>
      <Alert>
        <InfoIcon aria-hidden="true" />
        <AlertTitle>Shown once</AlertTitle>
        <AlertDescription>
          These codes won&apos;t appear again. Each one turns two-factor
          authentication off if you lose your authenticator app.
        </AlertDescription>
      </Alert>
      <CodeBlock>
        <CodeBlockHeader>
          <CodeBlockTitle>Recovery codes</CodeBlockTitle>
          <CodeBlockActions>
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={handleDownload}
            >
              <DownloadIcon data-icon="inline-start" aria-hidden="true" />
              Download
            </Button>
            <CodeBlockCopyButton value={codesText} />
          </CodeBlockActions>
        </CodeBlockHeader>
        <CodeBlockContent lineNumbers>{codesText}</CodeBlockContent>
      </CodeBlock>
      <Field orientation="horizontal" className="w-fit">
        <Checkbox
          ref={checkboxRef}
          id="mfa-recovery-saved"
          checked={saved}
          onCheckedChange={(checked) => setSaved(checked === true)}
        />
        <FieldLabel htmlFor="mfa-recovery-saved" className="font-normal">
          I&apos;ve saved these codes somewhere safe
        </FieldLabel>
      </Field>
      <div className="flex justify-end">
        <Button type="button" disabled={!saved} onClick={onDone}>
          Done
        </Button>
      </div>
    </div>
  );
}
