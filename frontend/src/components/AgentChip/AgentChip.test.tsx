import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AgentChip } from "./AgentChip";

describe("AgentChip", () => {
  it("renders the agent name", () => {
    render(<AgentChip name="Claude" />);
    expect(screen.getByText("Claude")).toBeInTheDocument();
  });

  it("defaults to the idle status", () => {
    render(<AgentChip name="Claude" />);
    const status = screen.getByLabelText("Status: Idle");
    expect(status).toHaveClass("agent-chip__status--idle");
    expect(status).toHaveTextContent("Idle");
  });

  it("renders the working status", () => {
    render(<AgentChip name="Codex" status="working" />);
    const status = screen.getByLabelText("Status: Working");
    expect(status).toHaveClass("agent-chip__status--working");
  });

  it("renders the blocked status", () => {
    render(<AgentChip name="Codex" status="blocked" />);
    expect(screen.getByLabelText("Status: Blocked")).toHaveClass("agent-chip__status--blocked");
  });

  it("renders the done status", () => {
    render(<AgentChip name="Codex" status="done" />);
    expect(screen.getByLabelText("Status: Done")).toHaveClass("agent-chip__status--done");
  });

  it("renders an avatar with initials derived from the name", () => {
    render(<AgentChip name="Claude Code" />);
    expect(screen.getByText("CC")).toBeInTheDocument();
  });

  it("renders an avatar image when avatarSrc is given", () => {
    render(<AgentChip name="Codex" avatarSrc="https://example.test/codex.png" />);
    expect(screen.getByRole("img", { name: "Codex" })).toHaveAttribute(
      "src",
      "https://example.test/codex.png",
    );
  });
});
