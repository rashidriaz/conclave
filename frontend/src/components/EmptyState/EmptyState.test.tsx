import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { EmptyState } from "./EmptyState";

describe("EmptyState", () => {
  it("renders the title", () => {
    render(<EmptyState title="No tickets yet" />);
    expect(screen.getByText("No tickets yet")).toBeInTheDocument();
  });

  it("renders a description when given", () => {
    render(<EmptyState title="No tickets yet" description="Create your first ticket to get started." />);
    expect(screen.getByText("Create your first ticket to get started.")).toBeInTheDocument();
  });

  it("does not render a description when not given", () => {
    const { container } = render(<EmptyState title="No tickets yet" />);
    expect(container.querySelector(".empty-state__description")).not.toBeInTheDocument();
  });

  it("renders an action when given", () => {
    render(<EmptyState title="No tickets yet" action={<button>Create ticket</button>} />);
    expect(screen.getByRole("button", { name: "Create ticket" })).toBeInTheDocument();
  });

  it("renders the default icon when no icon is given", () => {
    const { container } = render(<EmptyState title="No tickets yet" />);
    expect(container.querySelector(".empty-state__icon svg")).toBeInTheDocument();
  });

  it("renders a custom icon when given", () => {
    render(<EmptyState title="No tickets yet" icon={<span data-testid="custom-icon" />} />);
    expect(screen.getByTestId("custom-icon")).toBeInTheDocument();
  });

  it("has role=status for screen-reader announcement", () => {
    render(<EmptyState title="No tickets yet" />);
    expect(screen.getByRole("status")).toBeInTheDocument();
  });
});
