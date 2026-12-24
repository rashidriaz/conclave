import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { FilterPills } from "./FilterPills";

const OPTIONS = [
  { value: "bug", label: "Bug" },
  { value: "feature", label: "Feature" },
  { value: "chore", label: "Chore" },
];

describe("FilterPills", () => {
  it("renders every option", () => {
    render(<FilterPills options={OPTIONS} selected={[]} onChange={vi.fn()} />);
    expect(screen.getByRole("button", { name: "Bug" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Feature" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Chore" })).toBeInTheDocument();
  });

  it("marks selected pills with aria-pressed=true", () => {
    render(<FilterPills options={OPTIONS} selected={["bug"]} onChange={vi.fn()} />);
    expect(screen.getByRole("button", { name: "Bug" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Feature" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
  });

  it("adds a value to the selection when an unselected pill is clicked", async () => {
    const onChange = vi.fn();
    render(<FilterPills options={OPTIONS} selected={["bug"]} onChange={onChange} />);
    await userEvent.click(screen.getByRole("button", { name: "Feature" }));
    expect(onChange).toHaveBeenCalledWith(["bug", "feature"]);
  });

  it("removes a value from the selection when a selected pill is clicked", async () => {
    const onChange = vi.fn();
    render(<FilterPills options={OPTIONS} selected={["bug", "feature"]} onChange={onChange} />);
    await userEvent.click(screen.getByRole("button", { name: "Bug" }));
    expect(onChange).toHaveBeenCalledWith(["feature"]);
  });

  it("supports multiple selections at once", () => {
    render(<FilterPills options={OPTIONS} selected={["bug", "chore"]} onChange={vi.fn()} />);
    expect(screen.getByRole("button", { name: "Bug" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Chore" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Feature" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
  });

  it("uses a default aria-label of 'Filters'", () => {
    render(<FilterPills options={OPTIONS} selected={[]} onChange={vi.fn()} />);
    expect(screen.getByRole("group", { name: "Filters" })).toBeInTheDocument();
  });

  it("accepts a custom aria-label", () => {
    render(
      <FilterPills options={OPTIONS} selected={[]} onChange={vi.fn()} aria-label="Ticket type" />,
    );
    expect(screen.getByRole("group", { name: "Ticket type" })).toBeInTheDocument();
  });
});
