import type { Meta, StoryObj } from "@storybook/react-vite";
import { PRDetailScreen, type DiffFile, type ReviewComment, type CheckItem } from "./PRDetailScreen";

const FILES: DiffFile[] = [
  {
    path: "application/orchestration/worktree_spawner.go",
    add: 142,
    del: 4,
    lines: [
      { text: '+ log.Info("fork path", path)', isAdd: true },
      { text: "+ worktree, err := fork(ticketBranch, taskName)", isAdd: true },
      { text: "- worktree, err := fork(taskName)", isAdd: false },
      { text: "  if err != nil { return err }", isAdd: true },
    ],
  },
  {
    path: "application/orchestration/worktree_spawner_test.go",
    add: 38,
    del: 0,
    lines: [
      { text: "+ func TestFork_LogsPathBeforeFork(t *testing.T) {", isAdd: true },
      { text: "+   ...asserts log line precedes fork call...", isAdd: true },
      { text: "+ }", isAdd: true },
    ],
  },
  {
    path: "application/orchestration/sweeper.go",
    add: 4,
    del: 2,
    lines: [
      { text: "+ // orphans are now findable via the pre-fork log line", isAdd: true },
      { text: "- // sweeper has no record of in-flight forks", isAdd: false },
    ],
  },
  {
    path: "docs/decisions/ADR-07-worktree-forking.md",
    add: 2,
    del: 17,
    lines: [
      { text: "- (removed: outdated note about shared worktrees)", isAdd: false },
      { text: "+ Worktrees are forked, never shared, across tasks.", isAdd: true },
    ],
  },
];

const COMMENTS: ReviewComment[] = [
  { who: "Codex", file: "worktree_spawner.go:48", text: "Fork happens before the context payload is wired, matches the plan from chat. One thing: what happens if the process dies between the fork and the log write?" },
  { who: "Claude", file: "worktree_spawner.go:61", text: "Good catch — moving the log write before the fork call so the sweeper always has a record, even of a fork that never completed." },
  { who: "Codex", file: "worktree_spawner.go:61", text: "That ordering also closes the ADR-07 gap. Looks correct now." },
];

const CHANGES_COMMENT: ReviewComment = {
  who: "Codex",
  file: "sweeper.go:12",
  text: "On a second look: the sweeper comment says orphans are now findable, but there's no test asserting the sweeper actually picks them up. Add a sweeper-side test before this merges.",
};

const CHECKS: CheckItem[] = [
  { text: "worktree_spawner_test.go — log write precedes fork call", passed: true, time: "6m ago" },
  { text: "worktree_spawner_test.go — fork creates isolated worktree", passed: true, time: "6m ago" },
  { text: "lint — gofmt / govet", passed: true, time: "7m ago" },
  { text: "dedup-safe ReviewCycle claim", passed: true, time: "9m ago" },
];

const meta = {
  title: "Screens/PRDetailScreen",
  component: PRDetailScreen,
  tags: ["autodocs"],
  args: {
    repo: "conclave",
    number: 142,
    title: "feat: worktree spawner for per-task forks (CNV-104)",
    author: "claude-agent",
    opened: "12m ago",
    ticket: "CNV-104",
    branchFlow: "task/cnv-104-spawner → cnv-104",
    githubUrl: "https://github.com/example/conclave/pull/142",
    files: FILES,
    comments: COMMENTS,
    changesRequestedComment: CHANGES_COMMENT,
    checks: CHECKS,
  },
} satisfies Meta<typeof PRDetailScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
