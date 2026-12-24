import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Badge } from "./Badge";

describe("Badge", () => {
  it("renders its children", () => {
    render(<Badge>Backlog</Badge>);
    expect(screen.getByText("Backlog")).toBeInTheDocument();
  });

  it("defaults to the neutral variant", () => {
    render(<Badge>Backlog</Badge>);
    expect(screen.getByText("Backlog")).toHaveClass("badge--neutral");
  });

  it("applies the given variant class", () => {
    render(<Badge variant="success">Done</Badge>);
    expect(screen.getByText("Done")).toHaveClass("badge--success");
  });

  it("merges a caller-provided className", () => {
    render(
      <Badge variant="danger" className="extra">
        Blocked
      </Badge>,
    );
    const badge = screen.getByText("Blocked");
    expect(badge).toHaveClass("badge--danger");
    expect(badge).toHaveClass("extra");
  });

  it("forwards other span props", () => {
    render(<Badge title="Ticket status">Backlog</Badge>);
    expect(screen.getByText("Backlog")).toHaveAttribute("title", "Ticket status");
  });
});
