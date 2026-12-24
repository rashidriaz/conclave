import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { OrchestrationScreen, type AgentRun, type TicketGraph } from "./OrchestrationScreen";

const RUNS: AgentRun[] = [
  {
    id: "run-4471",
    ticket: "CNV-104",
    task: "Worktree spawner for per-task forks",
    agentName: "Claude",
    status: "done",
    duration: "04:51",
    primaryAction: "View",
    hasDetail: true,
  },
  {
    id: "run-4465",
    ticket: "CNV-111",
    task: "Council: opposite-provider assignment",
    agentName: "Codex",
    status: "failed",
    duration: "02:47",
    primaryAction: "Retry",
    hasDetail: false,
  },
];

const GRAPHS: TicketGraph[] = [
  {
    ticket: "CNV-104",
    branch: "cnv-104",
    tasks: [
      {
        label: "Worktree spawner",
        agentName: "Claude",
        reviewAgentName: "Codex",
        reviewStatus: "in review",
        hasPr: true,
        hasLink: true,
      },
    ],
  },
];

function renderScreen(onOpenRunDetail?: (id: string) => void) {
  return render(
    <OrchestrationScreen
      runs={RUNS}
      ticketGraphs={GRAPHS}
      tasksByTicket={{ "CNV-104": ["Ticket e2e smoke run"], "CNV-111": ["Ticket e2e smoke run"] }}
      playbookOptions={[{ name: "dependency-bump-changelog", specialist: "dependency-updater" }]}
      onOpenRunDetail={onOpenRunDetail}
    />,
  );
}

describe("OrchestrationScreen", () => {
  it("renders the run table by default", () => {
    renderScreen();
    expect(screen.getByText("run-4471")).toBeInTheDocument();
    expect(screen.getByText("Worktree spawner for per-task forks")).toBeInTheDocument();
  });

  it("filters runs by status", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: /Failed/ }));
    expect(screen.queryByText("run-4471")).not.toBeInTheDocument();
    expect(screen.getByText("run-4465")).toBeInTheDocument();
  });

  it("retries a failed run, moving it to queued with a Cancel action", async () => {
    renderScreen();
    const row = screen.getByText("run-4465").closest("tr");
    if (!row) throw new Error("row not found");
    await userEvent.click(within(row).getByRole("button", { name: "Retry" }));
    expect(within(row).getByText("queued")).toBeInTheDocument();
    expect(within(row).getByRole("button", { name: "Cancel" })).toBeInTheDocument();
  });

  it("calls onOpenRunDetail when View is clicked", async () => {
    const onOpenRunDetail = vi.fn();
    renderScreen(onOpenRunDetail);
    await userEvent.click(screen.getByRole("button", { name: "View" }));
    expect(onOpenRunDetail).toHaveBeenCalledWith("run-4471");
  });

  it("switches to Graph view and shows the active ticket's task chain", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Graph" }));
    expect(screen.getByText("cnv-104")).toBeInTheDocument();
    expect(screen.getByText("Worktree spawner")).toBeInTheDocument();
  });

  it("opens the spawn dialog and adds a queued run on confirm", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "+ Spawn run" }));
    expect(screen.getByRole("dialog", { name: "Spawn an agent run" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Spawn run" }));
    expect(screen.getByText("run-4472")).toBeInTheDocument();
  });

  it("switches the spawn dialog to manual mode", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "+ Spawn run" }));
    await userEvent.click(screen.getByRole("button", { name: "Manual" }));
    expect(
      screen.getByText(/No agent is spawned — this just tracks the task/),
    ).toBeInTheDocument();
  });
});
