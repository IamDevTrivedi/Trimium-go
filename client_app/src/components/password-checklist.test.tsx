import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { PasswordChecklist } from "@/components/password-checklist";
import { PASSWORD_REQUIREMENTS } from "@/lib/validation/password";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

// Meets every requirement: 10 characters, upper, lower, digit, special.
const FULL_PASSWORD = "Abcdefg12!";

function requirementItem(label: string): HTMLLIElement {
  const item = screen.getByText(label).closest("li");
  if (item === null) {
    throw new Error(`no list item for the requirement "${label}"`);
  }
  return item;
}

describe("PasswordChecklist", () => {
  it("renders the list with an accessible name", () => {
    render(<PasswordChecklist password="" />);

    expect(
      screen.getByRole("list", { name: "Password requirements" }),
    ).toBeInTheDocument();
  });

  it("renders the five requirement labels", () => {
    render(<PasswordChecklist password="" />);

    expect(screen.getByText("10–128 characters")).toBeInTheDocument();
    expect(screen.getByText("An uppercase letter")).toBeInTheDocument();
    expect(screen.getByText("A lowercase letter")).toBeInTheDocument();
    expect(screen.getByText("A number")).toBeInTheDocument();
    expect(screen.getByText("A special character")).toBeInTheDocument();
  });

  it("renders one item per requirement, in order", () => {
    render(<PasswordChecklist password="" />);

    const items = within(screen.getByRole("list")).getAllByRole("listitem");
    expect(items).toHaveLength(PASSWORD_REQUIREMENTS.length);
    for (const [index, rule] of PASSWORD_REQUIREMENTS.entries()) {
      expect(within(items[index]).getByText(rule.label)).toBeInTheDocument();
    }
  });

  it("renders an icon in every item", () => {
    render(<PasswordChecklist password="" />);

    for (const item of screen.getAllByRole("listitem")) {
      const icon = item.querySelector("svg");
      expect(icon).not.toBeNull();
      expect(icon).toHaveAttribute("aria-hidden", "true");
    }
  });

  it("marks nothing met for an empty password", () => {
    render(<PasswordChecklist password="" />);

    expect(screen.queryAllByText("(met)")).toHaveLength(0);
    expect(screen.getAllByText("(not met)")).toHaveLength(
      PASSWORD_REQUIREMENTS.length,
    );
    for (const item of screen.getAllByRole("listitem")) {
      expect(item).toHaveClass("text-muted-foreground");
    }
  });

  it("marks every requirement met for a password that satisfies them all", () => {
    render(<PasswordChecklist password={FULL_PASSWORD} />);

    expect(screen.queryAllByText("(not met)")).toHaveLength(0);
    expect(screen.getAllByText("(met)")).toHaveLength(
      PASSWORD_REQUIREMENTS.length,
    );
    for (const item of screen.getAllByRole("listitem")) {
      expect(item).toHaveClass("text-foreground");
    }
  });

  it("switches items to the met state as the password strengthens", () => {
    const { rerender } = render(<PasswordChecklist password="" />);

    rerender(<PasswordChecklist password="abcdefghij" />); // length + lowercase
    expect(screen.getAllByText("(met)")).toHaveLength(2);

    rerender(<PasswordChecklist password="Abcdefghij" />); // + uppercase
    expect(screen.getAllByText("(met)")).toHaveLength(3);

    rerender(<PasswordChecklist password="Abcdefg123" />); // + number
    expect(screen.getAllByText("(met)")).toHaveLength(4);

    rerender(<PasswordChecklist password={FULL_PASSWORD} />); // + special
    expect(screen.getAllByText("(met)")).toHaveLength(5);
    expect(screen.queryAllByText("(not met)")).toHaveLength(0);
  });

  it.each([
    { password: "" },
    { password: " " },
    { password: "ab" },
    { password: "abcdefghij" },
    { password: "Abcdefg123" },
    { password: FULL_PASSWORD },
  ])('agrees with the validation module for "$password"', ({ password }) => {
    render(<PasswordChecklist password={password} />);

    for (const rule of PASSWORD_REQUIREMENTS) {
      const item = requirementItem(rule.label);
      const met = rule.met(password);
      expect(item).toHaveClass(
        met ? "text-foreground" : "text-muted-foreground",
      );
      expect(
        within(item).getByText(met ? "(met)" : "(not met)"),
      ).toBeInTheDocument();
    }
  });
});
