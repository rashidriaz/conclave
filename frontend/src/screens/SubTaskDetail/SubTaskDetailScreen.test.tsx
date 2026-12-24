import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { SubTaskDetailScreen } from "./SubTaskDetailScreen";

function renderScreen(onBack?: () => void, onViewRun?: () => void) {
  return render(
    <SubTaskDetailScreen
      subTaskKey="CNV-104-1"
      ticketKey="CNV-104"
      initialTitle="Worktree spawner for per-task forks"
      initialDescription="Fork an isolated git worktree per sub-task."
      satisfies="FR9 — spawn must fork a worktree per task"
      initialStatus="in-review"
      meta={[{ label: "Worktree", value: "cnv-104-spawner" }]}
      activity={[{ text: "Status changed to In review", time: "12m ago" }]}
      onBack={onBack}
      onViewRun={onViewRun}
    />,
  );
}

describe("SubTaskDetailScreen", () => {
  it("renders the editable title with its initial value", () => {
    renderScreen();
    expect(screen.getByLabelText("Sub-task title")).toHaveValue(
      "Worktree spawner for per-task forks",
    );
  });

  it("lets the title be edited", async () => {
    renderScreen();
    const titleInput = screen.getByLabelText("Sub-task title");
    await userEvent.clear(titleInput);
    await userEvent.type(titleInput, "Renamed sub-task");
    expect(titleInput).toHaveValue("Renamed sub-task");
  });

  it("renders the description and its satisfies hint", () => {
    renderScreen();
    expect(screen.getByLabelText("Sub-task description")).toHaveValue(
      "Fork an isolated git worktree per sub-task.",
    );
    expect(screen.getByText(/Satisfies FR9/)).toBeInTheDocument();
  });

  it("marks In review as the initial active status", () => {
    renderScreen();
    expect(screen.getByRole("button", { name: "In review" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
  });

  it("switches the active status when another is clicked", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Done" }));
    expect(screen.getByRole("button", { name: "Done" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "In review" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
  });

  it("defaults the assignee to Claude and switches to Codex", async () => {
    renderScreen();
    expect(screen.getByRole("button", { name: "Claude" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: "Codex" }));
    expect(screen.getByRole("button", { name: "Codex" })).toHaveAttribute("aria-pressed", "true");
  });

  it("disables the comment composer after sending", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Comment" }));
    expect(screen.getByRole("button", { name: "Sent" })).toBeDisabled();
    expect(screen.getByLabelText("Comment")).toBeDisabled();
  });

  it("calls onViewRun when the linked-run button is clicked", async () => {
    const onViewRun = vi.fn();
    renderScreen(undefined, onViewRun);
    await userEvent.click(screen.getByRole("button", { name: "View linked run →" }));
    expect(onViewRun).toHaveBeenCalledTimes(1);
  });

  it("calls onBack when the back link is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(onBack);
    await userEvent.click(screen.getByRole("button", { name: /sub-tasks$/ }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
