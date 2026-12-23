import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { PRReviewsScreen, type PullRequest } from "./PRReviewsScreen";

const PRS: PullRequest[] = [
  {
    repo: "conclave",
    number: 142,
    title: "feat: worktree spawner for per-task forks (CNV-104)",
    author: "claude-agent",
    opened: "12m ago",
    state: "reviewing",
    reviewerName: "Codex",
    claimed: "9m ago",
    hasDetail: true,
    githubUrl: "https://github.com/example/conclave/pull/142",
    ticket: "CNV-104",
  },
  {
    repo: "conclave-platform",
    number: 58,
    title: "chore: MCP context server tool contracts (CNV-096)",
    author: "claude-agent",
    opened: "3h ago",
    state: "conflict",
    reviewerName: "Codex",
    claimed: "2h ago",
    hasDetail: false,
    githubUrl: "https://github.com/example/conclave-platform/pull/58",
    ticket: "CNV-096",
  },
];

function renderScreen(onOpenDetail?: (pr: PullRequest) => void) {
  return render(<PRReviewsScreen prs={PRS} onOpenDetail={onOpenDetail} />);
}

describe("PRReviewsScreen", () => {
  it("renders each PR with its repo/number, title, and state", () => {
    renderScreen();
    expect(screen.getByText("conclave #142")).toBeInTheDocument();
    expect(screen.getByText("feat: worktree spawner for per-task forks (CNV-104)")).toBeInTheDocument();
    expect(screen.getByText("reviewing")).toBeInTheDocument();
  });

  it("filters PRs by state", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: /Conflicts/ }));
    expect(screen.queryByText("conclave #142")).not.toBeInTheDocument();
    expect(screen.getByText("conclave-platform #58")).toBeInTheDocument();
  });

  it("shows the empty state when a filter matches nothing", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: /Changes requested/ }));
    expect(screen.getByText("No PRs match this filter.")).toBeInTheDocument();
  });

  it("renders the title as a clickable link only when hasDetail is true", () => {
    renderScreen();
    expect(
      screen.getByRole("button", { name: "feat: worktree spawner for per-task forks (CNV-104)" }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "chore: MCP context server tool contracts (CNV-096)" }),
    ).not.toBeInTheDocument();
  });

  it("calls onOpenDetail when a detail-linked title is clicked", async () => {
    const onOpenDetail = vi.fn();
    renderScreen(onOpenDetail);
    await userEvent.click(
      screen.getByRole("button", { name: "feat: worktree spawner for per-task forks (CNV-104)" }),
    );
    expect(onOpenDetail).toHaveBeenCalledWith(PRS[0]);
  });
});
