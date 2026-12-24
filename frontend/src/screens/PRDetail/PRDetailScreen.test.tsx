import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import {
  PRDetailScreen,
  type DiffFile,
  type ReviewComment,
  type CheckItem,
} from "./PRDetailScreen";

const FILES: DiffFile[] = [
  {
    path: "application/orchestration/worktree_spawner.go",
    add: 142,
    del: 4,
    lines: [
      { text: '+ log.Info("fork path", path)', isAdd: true },
      { text: "- worktree, err := fork(taskName)", isAdd: false },
    ],
  },
];

const COMMENTS: ReviewComment[] = [
  {
    who: "Codex",
    file: "worktree_spawner.go:48",
    text: "Fork happens before the context payload is wired.",
  },
];

const CHANGES_COMMENT: ReviewComment = {
  who: "Codex",
  file: "sweeper.go:12",
  text: "Add a sweeper-side test before this merges.",
};

const CHECKS: CheckItem[] = [
  {
    text: "worktree_spawner_test.go — fork creates isolated worktree",
    passed: true,
    time: "6m ago",
  },
];

function renderScreen(
  onBack?: () => void,
  onApprove?: () => void,
  onRequestChanges?: () => void,
) {
  return render(
    <PRDetailScreen
      repo="conclave"
      number={142}
      title="feat: worktree spawner for per-task forks (CNV-104)"
      author="claude-agent"
      opened="12m ago"
      ticket="CNV-104"
      branchFlow="task/cnv-104-spawner → cnv-104"
      githubUrl="https://github.com/example/conclave/pull/142"
      files={FILES}
      comments={COMMENTS}
      changesRequestedComment={CHANGES_COMMENT}
      checks={CHECKS}
      onBack={onBack}
      onApprove={onApprove}
      onRequestChanges={onRequestChanges}
    />,
  );
}

describe("PRDetailScreen", () => {
  it("renders the PR header with pending status", () => {
    renderScreen();
    expect(screen.getByText("conclave #142")).toBeInTheDocument();
    expect(screen.getByText("reviewing")).toBeInTheDocument();
  });

  it("renders the Diff tab by default with file stats", () => {
    renderScreen();
    expect(screen.getByText("application/orchestration/worktree_spawner.go")).toBeInTheDocument();
    expect(screen.getAllByText("+142").length).toBeGreaterThan(0);
  });

  it("expands a file's diff lines on click", async () => {
    renderScreen();
    await userEvent.click(
      screen.getByRole("button", { name: /application\/orchestration\/worktree_spawner\.go/ }),
    );
    expect(screen.getByText('+ log.Info("fork path", path)')).toBeInTheDocument();
  });

  it("switches to the Review thread tab", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Review thread" }));
    expect(
      screen.getByText("Fork happens before the context payload is wired."),
    ).toBeInTheDocument();
  });

  it("switches to the Checks tab", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("tab", { name: "Checks" }));
    expect(screen.getByText(/fork creates isolated worktree/)).toBeInTheDocument();
  });

  it("approves the PR, updating the header and hiding the verdict buttons", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(screen.getByText("approved")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument();
  });

  it("requests changes, appending the changes-requested comment to the thread", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Request changes" }));
    expect(screen.getByText("changes requested")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("tab", { name: "Review thread" }));
    expect(screen.getByText("Add a sweeper-side test before this merges.")).toBeInTheDocument();
  });

  it("calls onApprove when the Approve button is clicked", async () => {
    const onApprove = vi.fn();
    renderScreen(undefined, onApprove);
    await userEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onApprove).toHaveBeenCalledTimes(1);
  });

  it("calls onRequestChanges when the Request changes button is clicked", async () => {
    const onRequestChanges = vi.fn();
    renderScreen(undefined, undefined, onRequestChanges);
    await userEvent.click(screen.getByRole("button", { name: "Request changes" }));
    expect(onRequestChanges).toHaveBeenCalledTimes(1);
  });

  it("calls onBack when the back link is clicked", async () => {
    const onBack = vi.fn();
    renderScreen(onBack);
    await userEvent.click(screen.getByRole("button", { name: "← PR Reviews" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });
});
