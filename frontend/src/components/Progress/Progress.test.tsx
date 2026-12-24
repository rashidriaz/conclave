import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Spinner } from "./Spinner";
import { ProgressBar } from "./ProgressBar";

describe("Spinner", () => {
  it("renders with role=status and a default label", () => {
    render(<Spinner />);
    expect(screen.getByRole("status", { name: "Loading" })).toBeInTheDocument();
  });

  it("accepts a custom label", () => {
    render(<Spinner label="Saving ticket" />);
    expect(screen.getByRole("status", { name: "Saving ticket" })).toBeInTheDocument();
  });

  it("defaults to the md size", () => {
    render(<Spinner />);
    expect(screen.getByRole("status")).toHaveClass("spinner--md");
  });

  it("applies the given size class", () => {
    render(<Spinner size="lg" />);
    expect(screen.getByRole("status")).toHaveClass("spinner--lg");
  });
});

describe("ProgressBar", () => {
  it("sets aria-valuenow/min/max from value and max", () => {
    render(<ProgressBar value={40} />);
    const bar = screen.getByRole("progressbar");
    expect(bar).toHaveAttribute("aria-valuenow", "40");
    expect(bar).toHaveAttribute("aria-valuemin", "0");
    expect(bar).toHaveAttribute("aria-valuemax", "100");
  });

  it("clamps a value above max to max", () => {
    render(<ProgressBar value={150} max={100} />);
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "100");
  });

  it("clamps a negative value to 0", () => {
    render(<ProgressBar value={-10} />);
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "0");
  });

  it("renders a label when given", () => {
    render(<ProgressBar value={50} label="Storage used" />);
    expect(screen.getByText("Storage used")).toBeInTheDocument();
  });

  it("applies the given variant class to the fill", () => {
    const { container } = render(<ProgressBar value={50} variant="danger" />);
    expect(container.querySelector(".progress-bar__fill")).toHaveClass(
      "progress-bar__fill--danger",
    );
  });
});
