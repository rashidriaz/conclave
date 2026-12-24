import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { RunDetailScreen, type Decision } from "./RunDetailScreen";

const META = [{ label: "Agent", value: "Claude Code" }];
const TIMELINE = [{ text: "Status → done · PR #142 opened", time: "just now" }];
const LOGS = [{ time: "21:08:17", text: "reading ticket requirements..." }];
const CONTEXT = [{ kind: "Requirement", text: "FR9 — spawn must fork a worktree per task" }];
const DECISIONS: Decision[] = [
  {
    title: "Which test runner to invoke",
    time: "21:09:03",
    chose: "go test ./application/orchestration/...",
    over: "running the full repo test suite",
    why: "ticket's own gate only requires the touched package to pass.",
  },
];

function renderScreen(hitlWasOn: boolean, onBack?: () => void, onOpenPr?: () => void) {
  return render(
    <RunDetailScreen
      runId="run-4471"
      title="Worktree spawner for per-task forks"
      status="done"
      ticket="CNV-104"
      branch="task/cnv-104-spawner"
      prNumber="#142"
      hitlWasOn={hitlWasOn}
      meta={META}
      timeline={TIMELINE}
      logs={LOGS}
      contextItems={CONTEXT}
      decisions={hitlWasOn ? [] : DECISIONS}
      onBack={onBack}
      onOpenPr={onOpenPr}
    />,
  );
}

describe("RunDetailScreen", () => {
  it("renders the run header", () => {
    renderScreen(false);
    expect(screen.getByText("run-4471")).toBeInTheDocument();
    expect(screen.getByText("Worktree spawner for per-task forks")).toBeInTheDocument();
    expect(screen.getByText("done")).toBeInTheDocument();
  });

  it("shows the HITL-off banner when the run was autonomous", () => {
    renderScreen(false);
    expect(screen.getByText(/went without discretionary human-in-the-loop/)).toBeInTheDocument();
  });

  it("hides the HITL-off banner when HITL was on", () => {
    renderScreen(true);
    expect(screen.queryByText(/went without discretionary human-in-the-loop/)).not.toBeInTheDocument();
  });

  it("renders the Overview tab's meta and timeline by default", () => {
    renderScreen(false);
    expect(screen.getByText("Claude Code")).toBeInTheDocument();
    expect(screen.getByText("Status → done · PR #142 opened", { exact: false })).toBeInTheDocument();
  });

  it("switches to the Logs tab", async () => {
    renderScreen(false);
    await userEvent.click(screen.getByRole("tab", { name: "Logs" }));
    expect(screen.getByText(/reading ticket requirements/)).toBeInTheDocument();
  });

  it("switches to the Context tab", async () => {
    renderScreen(false);
    await userEvent.click(screen.getByRole("tab", { name: "Context" }));
    expect(screen.getByText("FR9 — spawn must fork a worktree per task")).toBeInTheDocument();
  });

  it("shows decisions on the Decisions tab when the run was autonomous", async () => {
    renderScreen(false);
    await userEvent.click(screen.getByRole("tab", { name: "Decisions" }));
    expect(screen.getByText("Which test runner to invoke")).toBeInTheDocument();
    expect(screen.getByText("ran autonomously")).toBeInTheDocument();
  });

  it("shows the HITL-on empty state on Decisions when decisions is empty", async () => {
    renderScreen(true);
    await userEvent.click(screen.getByRole("tab", { name: "Decisions" }));
    expect(screen.getByText(/stopped for your discretionary approval/)).toBeInTheDocument();
  });

  it("calls onOpenPr when the PR link is clicked", async () => {
    const onOpenPr = vi.fn();
    renderScreen(false, undefined, onOpenPr);
    await userEvent.click(screen.getByRole("button", { name: "View PR #142" }));
    expect(onOpenPr).toHaveBeenCalledTimes(1);
  });

  it("calls onBack when the back link is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(false, onBack);
    await userEvent.click(screen.getByRole("button", { name: "← Orchestration" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
