import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Select } from "./Select";

const OPTIONS = [
  { value: "db", label: "Database" },
  { value: "api", label: "API" },
  { value: "frontend", label: "Frontend" },
];

describe("Select", () => {
  it("associates the label with the select via htmlFor/id", () => {
    render(<Select label="Area" options={OPTIONS} />);
    expect(screen.getByLabelText("Area")).toBeInTheDocument();
  });

  it("renders every option", () => {
    render(<Select label="Area" options={OPTIONS} />);
    expect(screen.getByRole("option", { name: "Database" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "API" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Frontend" })).toBeInTheDocument();
  });

  it("renders a disabled placeholder option when given one", () => {
    render(<Select label="Area" options={OPTIONS} placeholder="Choose an area" />);
    expect(screen.getByRole("option", { name: "Choose an area" })).toBeDisabled();
  });

  it("selecting an option calls onChange and updates the value", async () => {
    const onChange = vi.fn();
    render(<Select label="Area" options={OPTIONS} onChange={onChange} />);
    const select = screen.getByLabelText("Area");
    await userEvent.selectOptions(select, "api");
    expect(onChange).toHaveBeenCalled();
    expect(select).toHaveValue("api");
  });

  it("shows helper text when there is no error", () => {
    render(<Select label="Area" options={OPTIONS} helperText="Pick the closest area" />);
    expect(screen.getByText("Pick the closest area")).toBeInTheDocument();
  });

  it("shows the error message instead of helper text, with aria-invalid and role=alert", () => {
    render(
      <Select label="Area" options={OPTIONS} helperText="Pick the closest area" error="Area is required" />,
    );
    expect(screen.queryByText("Pick the closest area")).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Area is required");
    expect(screen.getByLabelText("Area")).toHaveAttribute("aria-invalid", "true");
  });

  it("forwards a ref to the underlying select element", () => {
    let ref: HTMLSelectElement | null = null;
    render(
      <Select
        label="Area"
        options={OPTIONS}
        ref={(el) => {
          ref = el;
        }}
      />,
    );
    expect(ref).toBeInstanceOf(HTMLSelectElement);
  });
});
