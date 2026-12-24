import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { DocumentGraphScreen, type SubTask } from "./DocumentGraphScreen";

const TASKS: SubTask[] = [
  {
    name: "Worktree spawner for per-task forks",
    worktree: "cnv-104-spawner",
    agentName: "Claude",
    branch: "task/cnv-104-spawner",
    reviewStatus: "in review",
    tests: [{ text: "fork creates isolated worktree", passed: true }],
    logs: [{ time: "21:08:17", text: "reading ticket requirements..." }],
  },
  {
    name: "Billion-context wiring into spawn payload",
    worktree: "cnv-104-context",
    agentName: "Codex",
    branch: "task/cnv-104-context",
    reviewStatus: "needs review",
    tests: [{ text: "reference passed, no copy", passed: true }],
    logs: [{ time: "21:41:02", text: "consulting Codex..." }],
  },
];

function renderScreen(onBack?: () => void) {
  return render(
    <DocumentGraphScreen
      ticketKey="CNV-104"
      title="CLI spawner: worktree create + billion-context wiring"
      statusLabel="in progress"
      mainAgentName="Claude Code"
      jiraUrl="https://jira.example.com/CNV-104"
      tasks={TASKS}
      ticketTests={[{ text: "full round trip", passed: false }]}
      requirements={["FR9 — spawn must fork a worktree per task"]}
      decisions={["ADR-07 — worktrees are forked, never shared"]}
      documentTests={[{ text: "fork creates isolated worktree", passed: true }]}
      taskLinks={["Worktree spawner → satisfies FR9"]}
      activity={[{ text: "Claude opened PR #142", time: "1h ago" }]}
      onBack={onBack}
    />,
  );
}

describe("DocumentGraphScreen", () => {
  it("renders the ticket header", () => {
    renderScreen();
    expect(screen.getByText(/CNV-104/)).toBeInTheDocument();
    expect(
      screen.getByText("CLI spawner: worktree create + billion-context wiring"),
    ).toBeInTheDocument();
    expect(screen.getByText("in progress")).toBeInTheDocument();
  });

  it("renders the Plan tab by default with the sub-task table", () => {
    renderScreen();
    expect(screen.getByText("Worktree spawner for per-task forks")).toBeInTheDocument();
    expect(screen.getByText("0 of 2 done")).toBeInTheDocument();
  });

  it("toggles a sub-task done and updates the count", async () => {
    renderScreen();
    const checkbox = screen.getByRole("checkbox", {
      name: /Mark "Worktree spawner for per-task forks" as done/,
    });
    await userEvent.click(checkbox);
    expect(screen.getByText("1 of 2 done")).toBeInTheDocument();
    expect(checkbox).toHaveAttribute("aria-checked", "true");
  });

  it("switches to the Agents tab and shows running agent nodes", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Agents" }));
    expect(
      screen.getByRole("button", { name: /Worktree spawner for per-task forks — show logs/ }),
    ).toBeInTheDocument();
  });

  it("shows live logs when an agent node is clicked", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Agents" }));
    await userEvent.click(
      screen.getByRole("button", { name: /Worktree spawner for per-task forks — show logs/ }),
    );
    expect(
      screen.getByText("reading ticket requirements...", { exact: false }),
    ).toBeInTheDocument();
  });

  it("switches to the Documents tab and shows linked requirements", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Documents" }));
    expect(screen.getByText("FR9 — spawn must fork a worktree per task")).toBeInTheDocument();
  });

  it("switches to the Activity tab and shows events", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Activity" }));
    expect(screen.getByText("Claude opened PR #142")).toBeInTheDocument();
  });

  it("filters chat messages by sub-task", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Chat" }));
    await userEvent.click(screen.getByRole("button", { name: /Billion-context wiring into…/ }));
    expect(screen.queryByText(/Forking the worktree/)).not.toBeInTheDocument();
  });

  it("calls onBack when the back link is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(onBack);
    await userEvent.click(screen.getByRole("button", { name: "← All tickets" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
