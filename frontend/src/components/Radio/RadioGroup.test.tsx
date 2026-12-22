import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { RadioGroup } from "./RadioGroup";

const OPTIONS = [
  { value: "low", label: "Low" },
  { value: "medium", label: "Medium" },
  { value: "high", label: "High" },
];

describe("RadioGroup", () => {
  it("renders the group label and every option", () => {
    render(<RadioGroup label="Priority" options={OPTIONS} />);
    expect(screen.getByText("Priority")).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Low" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Medium" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "High" })).toBeInTheDocument();
  });

  it("only one option can be selected at a time", async () => {
    render(<RadioGroup label="Priority" options={OPTIONS} defaultValue="low" />);
    const low = screen.getByRole("radio", { name: "Low" });
    const high = screen.getByRole("radio", { name: "High" });
    expect(low).toBeChecked();
    await userEvent.click(high);
    expect(high).toBeChecked();
    expect(low).not.toBeChecked();
  });

  it("calls onChange with the selected value", async () => {
    const onChange = vi.fn();
    render(<RadioGroup label="Priority" options={OPTIONS} onChange={onChange} />);
    await userEvent.click(screen.getByRole("radio", { name: "Medium" }));
    expect(onChange).toHaveBeenCalledWith("medium");
  });

  it("behaves as a controlled component when value is provided", async () => {
    const onChange = vi.fn();
    render(<RadioGroup label="Priority" options={OPTIONS} value="low" onChange={onChange} />);
    const high = screen.getByRole("radio", { name: "High" });
    await userEvent.click(high);
    expect(onChange).toHaveBeenCalledWith("high");
    expect(screen.getByRole("radio", { name: "Low" })).toBeChecked();
  });

  it("disables every option when disabled", () => {
    render(<RadioGroup label="Priority" options={OPTIONS} disabled />);
    for (const option of OPTIONS) {
      expect(screen.getByRole("radio", { name: option.label })).toBeDisabled();
    }
  });

  it("shows the error message instead of helper text, with role=alert", () => {
    render(
      <RadioGroup
        label="Priority"
        options={OPTIONS}
        helperText="Pick one"
        error="Priority is required"
      />,
    );
    expect(screen.queryByText("Pick one")).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Priority is required");
  });
});
