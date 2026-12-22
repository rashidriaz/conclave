import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Avatar } from "./Avatar";

describe("Avatar", () => {
  it("renders initials from a two-word name", () => {
    render(<Avatar name="Jamie Rivera" />);
    expect(screen.getByText("JR")).toBeInTheDocument();
  });

  it("renders a 2-letter prefix for a single-word name", () => {
    render(<Avatar name="Codex" />);
    expect(screen.getByText("CO")).toBeInTheDocument();
  });

  it("renders an image instead of initials when src is given", () => {
    render(<Avatar name="Jamie Rivera" src="https://example.test/avatar.png" />);
    const img = screen.getByRole("img", { name: "Jamie Rivera" });
    expect(img).toHaveAttribute("src", "https://example.test/avatar.png");
    expect(screen.queryByText("JR")).not.toBeInTheDocument();
  });

  it("defaults to the md size", () => {
    render(<Avatar name="Jamie Rivera" />);
    expect(screen.getByText("JR").closest(".avatar")).toHaveClass("avatar--md");
  });

  it("applies the given size class", () => {
    render(<Avatar name="Jamie Rivera" size="lg" />);
    expect(screen.getByText("JR").closest(".avatar")).toHaveClass("avatar--lg");
  });

  it("does not render a status dot by default", () => {
    render(<Avatar name="Jamie Rivera" />);
    expect(screen.queryByLabelText("online")).not.toBeInTheDocument();
  });

  it("renders a status dot when given", () => {
    render(<Avatar name="Jamie Rivera" status="busy" />);
    expect(screen.getByLabelText("busy")).toBeInTheDocument();
  });
});
