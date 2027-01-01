import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { PasswordInput } from "@/components/password-input";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

describe("PasswordInput", () => {
  it("renders a masked input passing value and autoComplete through", () => {
    render(
      <PasswordInput defaultValue="hunter2" autoComplete="new-password" />,
    );

    const input = screen.getByDisplayValue("hunter2");
    expect(input).toHaveAttribute("type", "password");
    expect(input).toHaveAttribute("autocomplete", "new-password");
  });

  it("leaves no data-disabled attribute on the group when enabled", () => {
    const { container } = render(<PasswordInput defaultValue="hunter2" />);

    const group = container.querySelector('[data-slot="input-group"]');
    expect(group).not.toBeNull();
    expect(group).not.toHaveAttribute("data-disabled");
  });

  it("toggles the input between password and text, flipping the button label", async () => {
    const user = userEvent.setup();
    render(<PasswordInput defaultValue="hunter2" />);

    const input = screen.getByDisplayValue("hunter2");
    const showButton = screen.getByRole("button", { name: "Show password" });
    expect(showButton).toHaveAttribute("aria-pressed", "false");

    await user.click(showButton);
    expect(input).toHaveAttribute("type", "text");
    expect(
      screen.getByRole("button", { name: "Hide password" }),
    ).toHaveAttribute("aria-pressed", "true");

    await user.click(screen.getByRole("button", { name: "Hide password" }));
    expect(input).toHaveAttribute("type", "password");
    expect(
      screen.getByRole("button", { name: "Show password" }),
    ).toBeInTheDocument();
  });

  it("disables both the input and the toggle button and marks the group data-disabled", () => {
    const { container } = render(
      <PasswordInput defaultValue="hunter2" disabled />,
    );

    expect(screen.getByDisplayValue("hunter2")).toBeDisabled();
    expect(screen.getByRole("button")).toBeDisabled();

    const group = container.querySelector('[data-slot="input-group"]');
    expect(group).toHaveAttribute("data-disabled", "true");
  });
});
