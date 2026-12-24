import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Input } from "./Input";

describe("Input", () => {
  it("associates the label with the input via htmlFor/id", () => {
    render(<Input label="Title" />);
    expect(screen.getByLabelText("Title")).toBeInTheDocument();
  });

  it("accepts typed input", async () => {
    render(<Input label="Title" />);
    const input = screen.getByLabelText("Title");
    await userEvent.type(input, "Fix the login bug");
    expect(input).toHaveValue("Fix the login bug");
  });

  it("shows helper text when there is no error", () => {
    render(<Input label="Title" helperText="Keep it short" />);
    expect(screen.getByText("Keep it short")).toBeInTheDocument();
  });

  it("shows the error message instead of helper text, with aria-invalid and role=alert", () => {
    render(<Input label="Title" helperText="Keep it short" error="Title is required" />);
    expect(screen.queryByText("Keep it short")).not.toBeInTheDocument();
    const error = screen.getByRole("alert");
    expect(error).toHaveTextContent("Title is required");
    expect(screen.getByLabelText("Title")).toHaveAttribute("aria-invalid", "true");
  });

  it("renders a required marker and sets the required attribute", () => {
    render(<Input label="Title" required />);
    expect(screen.getByLabelText(/^Title/)).toBeRequired();
    expect(screen.getByText("*")).toBeInTheDocument();
  });

  it("forwards a ref to the underlying input element", () => {
    let ref: HTMLInputElement | null = null;
    render(
      <Input
        label="Title"
        ref={(el) => {
          ref = el;
        }}
      />,
    );
    expect(ref).toBeInstanceOf(HTMLInputElement);
  });

  it("uses a caller-provided id instead of generating one", () => {
    render(<Input label="Title" id="ticket-title" />);
    expect(screen.getByLabelText("Title")).toHaveAttribute("id", "ticket-title");
  });
});
