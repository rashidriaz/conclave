import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Textarea } from "./Textarea";

describe("Textarea", () => {
  it("associates the label with the textarea via htmlFor/id", () => {
    render(<Textarea label="Description" />);
    expect(screen.getByLabelText("Description")).toBeInTheDocument();
  });

  it("accepts typed input", async () => {
    render(<Textarea label="Description" />);
    const textarea = screen.getByLabelText("Description");
    await userEvent.type(textarea, "Steps to reproduce...");
    expect(textarea).toHaveValue("Steps to reproduce...");
  });

  it("defaults to 4 rows", () => {
    render(<Textarea label="Description" />);
    expect(screen.getByLabelText("Description")).toHaveAttribute("rows", "4");
  });

  it("accepts a custom rows value", () => {
    render(<Textarea label="Description" rows={8} />);
    expect(screen.getByLabelText("Description")).toHaveAttribute("rows", "8");
  });

  it("shows helper text when there is no error", () => {
    render(<Textarea label="Description" helperText="Markdown supported" />);
    expect(screen.getByText("Markdown supported")).toBeInTheDocument();
  });

  it("shows the error message instead of helper text, with aria-invalid and role=alert", () => {
    render(
      <Textarea label="Description" helperText="Markdown supported" error="Description is required" />,
    );
    expect(screen.queryByText("Markdown supported")).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Description is required");
    expect(screen.getByLabelText("Description")).toHaveAttribute("aria-invalid", "true");
  });

  it("forwards a ref to the underlying textarea element", () => {
    let ref: HTMLTextAreaElement | null = null;
    render(
      <Textarea
        label="Description"
        ref={(el) => {
          ref = el;
        }}
      />,
    );
    expect(ref).toBeInstanceOf(HTMLTextAreaElement);
  });
});
