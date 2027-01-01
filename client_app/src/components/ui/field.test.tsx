import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { FieldError } from "@/components/ui/field";

// Vitest runs with `globals: false`, so RTL auto-cleanup never registers.
afterEach(cleanup);

describe("FieldError", () => {
  it("renders nothing without errors or children", () => {
    const { container } = render(<FieldError />);
    expect(container).toBeEmptyDOMElement();
  });

  it("renders nothing for an empty errors array", () => {
    const { container } = render(<FieldError errors={[]} />);
    expect(container).toBeEmptyDOMElement();
  });

  it("deduplicates repeated messages to a single text", () => {
    render(<FieldError errors={[{ message: "A" }, { message: "A" }]} />);

    expect(screen.getByText("A")).toBeInTheDocument();
    expect(screen.getAllByText("A")).toHaveLength(1);
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
  });

  it("lists distinct messages as list items inside an alert", () => {
    render(<FieldError errors={[{ message: "A" }, { message: "B" }]} />);

    const alert = screen.getByRole("alert");
    expect(alert).toHaveAttribute("data-slot", "field-error");

    const list = within(alert).getByRole("list");
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveTextContent("A");
    expect(items[1]).toHaveTextContent("B");
  });

  it("drops entries without a message", () => {
    render(<FieldError errors={[{}, { message: "B" }]} />);

    const list = screen.getByRole("list");
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(1);
    expect(items[0]).toHaveTextContent("B");
  });
});
