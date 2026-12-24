import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Checkbox } from "./Checkbox";

describe("Checkbox", () => {
  it("renders with a clickable label", () => {
    render(<Checkbox label="Notify me" />);
    expect(screen.getByRole("checkbox", { name: "Notify me" })).toBeInTheDocument();
  });

  it("toggles checked state on click", async () => {
    render(<Checkbox label="Notify me" />);
    const checkbox = screen.getByRole("checkbox", { name: "Notify me" });
    expect(checkbox).not.toBeChecked();
    await userEvent.click(checkbox);
    expect(checkbox).toBeChecked();
  });

  it("calls onChange when toggled", async () => {
    const onChange = vi.fn();
    render(<Checkbox label="Notify me" onChange={onChange} />);
    await userEvent.click(screen.getByRole("checkbox", { name: "Notify me" }));
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it("does not toggle when disabled", async () => {
    render(<Checkbox label="Notify me" disabled />);
    const checkbox = screen.getByRole("checkbox", { name: "Notify me" });
    await userEvent.click(checkbox);
    expect(checkbox).not.toBeChecked();
  });

  it("shows helper text when there is no error", () => {
    render(<Checkbox label="Notify me" helperText="Sends an email per update" />);
    expect(screen.getByText("Sends an email per update")).toBeInTheDocument();
  });

  it("shows the error message instead of helper text, with aria-invalid and role=alert", () => {
    render(
      <Checkbox
        label="Notify me"
        helperText="Sends an email per update"
        error="You must accept this"
      />,
    );
    expect(screen.queryByText("Sends an email per update")).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("You must accept this");
    expect(screen.getByRole("checkbox")).toHaveAttribute("aria-invalid", "true");
  });

  it("forwards a ref to the underlying input element", () => {
    let ref: HTMLInputElement | null = null;
    render(
      <Checkbox
        label="Notify me"
        ref={(el) => {
          ref = el;
        }}
      />,
    );
    expect(ref).toBeInstanceOf(HTMLInputElement);
  });
});
