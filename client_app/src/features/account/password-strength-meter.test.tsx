import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { PasswordStrengthMeter } from "@/features/account/password-strength-meter";
import { PASSWORD_REQUIREMENTS } from "@/lib/validation/password";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

// One password per met-requirement count. 0 met: whitespace only — under
// the length minimum, no case, no digit, and whitespace does not count as
// a special character.
const CASES = [
  { password: " ", met: 0, label: "Weak" },
  { password: "ab", met: 1, label: "Weak" },
  { password: "Ab", met: 2, label: "Weak" },
  { password: "Abcdefghij", met: 3, label: "Fair" },
  { password: "Abcdefg123", met: 4, label: "Good" },
  { password: "Abcdefg12!", met: 5, label: "Strong" },
];

describe("PasswordStrengthMeter", () => {
  it("renders nothing for an empty password", () => {
    const { container } = render(<PasswordStrengthMeter password="" />);

    expect(container).toBeEmptyDOMElement();
  });

  it("labels the meter", () => {
    render(<PasswordStrengthMeter password="Abcdefg12!" />);

    expect(screen.getByText("Password strength")).toBeInTheDocument();
  });

  it.each(CASES)('"$password" -> "$label" ($met of 5)', ({
    password,
    met,
    label,
  }) => {
    // The rows must agree with the validation module they stand for.
    expect(
      PASSWORD_REQUIREMENTS.filter((rule) => rule.met(password)),
    ).toHaveLength(met);

    render(<PasswordStrengthMeter password={password} />);

    const bar = screen.getByRole("progressbar");
    expect(bar).toHaveAttribute("aria-valuenow", String(met));
    expect(bar).toHaveAttribute("aria-valuemax", "5");
    expect(screen.getByText(label)).toBeInTheDocument();
  });

  it("updates the strength and value when the password changes", () => {
    const { rerender } = render(<PasswordStrengthMeter password="ab" />);
    expect(screen.getByText("Weak")).toBeInTheDocument();

    rerender(<PasswordStrengthMeter password="Abcdefg12!" />);
    expect(screen.getByText("Strong")).toBeInTheDocument();
    expect(screen.getByRole("progressbar")).toHaveAttribute(
      "aria-valuenow",
      "5",
    );
  });
});
