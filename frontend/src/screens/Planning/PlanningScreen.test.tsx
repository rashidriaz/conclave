import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { PlanningScreen } from "./PlanningScreen";

function renderScreen(onBack?: () => void) {
  return render(
    <PlanningScreen
      ticketKey="CNV-122"
      title="Secrets screen: OS keychain paste-to-store"
      statusLabel="draft"
      jiraSummary="As an operator, I want to paste a secret value once."
      acceptanceCriteria={["Never round-trips to disk", "Rotate preserves scope"]}
      jiraUrl="https://jira.example.com/CNV-122"
      subTasks={["Add-secret form", "Rotate-in-place", "Revoke confirm"]}
      onBack={onBack}
    />,
  );
}

describe("PlanningScreen", () => {
  it("renders the ticket key, title, and status", () => {
    renderScreen();
    expect(screen.getByText("CNV-122")).toBeInTheDocument();
    expect(screen.getByText("Secrets screen: OS keychain paste-to-store")).toBeInTheDocument();
    expect(screen.getByText("draft")).toBeInTheDocument();
  });

  it("renders the Jira summary and acceptance criteria", () => {
    renderScreen();
    expect(screen.getByText("As an operator, I want to paste a secret value once.")).toBeInTheDocument();
    expect(screen.getByText("Never round-trips to disk")).toBeInTheDocument();
  });

  it("shows the propose button before sub-tasks are proposed", () => {
    renderScreen();
    expect(screen.getByRole("button", { name: "Ask the agent to propose sub-tasks" })).toBeInTheDocument();
  });

  it("reveals sub-tasks after proposing", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Ask the agent to propose sub-tasks" }));
    expect(screen.getByText("Add-secret form")).toBeInTheDocument();
    expect(screen.getByText("Rotate-in-place")).toBeInTheDocument();
  });

  it("calls onBack when the approve button is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(onBack);
    await userEvent.click(screen.getByRole("button", { name: "Ask the agent to propose sub-tasks" }));
    await userEvent.click(screen.getByRole("button", { name: /Approve & create/ }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });

  it("defaults the chat to Claude and switches to Codex", async () => {
    renderScreen();
    expect(screen.getByText(/Claude Code — planning this ticket/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Codex" }));
    expect(screen.getByText(/Codex CLI — planning this ticket/)).toBeInTheDocument();
  });

  it("disables the composer after sending the scripted message", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Send" }));
    expect(screen.getByRole("button", { name: "Sent" })).toBeDisabled();
    expect(screen.getByLabelText("Message")).toBeDisabled();
  });

  it("calls onBack when the back link is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(onBack);
    await userEvent.click(screen.getByRole("button", { name: "← All tickets" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
