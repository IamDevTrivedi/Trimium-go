import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Label } from "@/components/ui/label";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

describe("Label", () => {
  it("forwards htmlFor and renders children", () => {
    render(<Label htmlFor="email">Email address</Label>);

    const label = screen.getByText("Email address");
    expect(label.tagName).toBe("LABEL");
    expect(label).toHaveAttribute("for", "email");
  });

  it("spreads extra props onto the label element", () => {
    render(
      <Label htmlFor="email" data-testid="email-label" title="Required">
        Email
      </Label>,
    );

    const label = screen.getByTestId("email-label");
    expect(label).toHaveAttribute("title", "Required");
  });

  it("merges className while keeping the data-slot attribute", () => {
    render(
      <Label htmlFor="email" className="text-lg">
        Email
      </Label>,
    );

    const label = screen.getByText("Email");
    expect(label).toHaveAttribute("data-slot", "label");
    expect(label.className).toContain("text-lg");
    expect(label.className).toContain("font-medium");
  });
});
