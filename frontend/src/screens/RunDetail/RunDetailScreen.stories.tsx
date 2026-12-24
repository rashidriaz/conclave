import type { Meta, StoryObj } from "@storybook/react-vite";
import { RunDetailScreen } from "./RunDetailScreen";

const meta = {
  title: "Screens/RunDetailScreen",
  component: RunDetailScreen,
  tags: ["autodocs"],
  args: {
    runId: "run-4471",
    title: "Worktree spawner for per-task forks",
    status: "done",
    ticket: "CNV-104",
    branch: "task/cnv-104-spawner",
    prNumber: "#142",
    hitlWasOn: false,
    meta: [
      { label: "Agent", value: "Claude Code" },
      { label: "Account", value: "console-key-1 (primary)" },
      { label: "Worktree", value: "cnv-104-spawner" },
      { label: "Branch", value: "task/cnv-104-spawner" },
      { label: "Started", value: "21:04:19 UTC" },
      { label: "Finished", value: "21:09:10 UTC" },
      { label: "Trigger", value: "spawned from Document Graph" },
    ],
    timeline: [
      { text: "Status → done · PR #142 opened against cnv-104", time: "just now" },
      { text: "Worktree forked at cnv-104-spawner", time: "50s ago" },
      { text: "Status → running", time: "1m ago" },
      { text: "Status → queued", time: "5m ago" },
      { text: 'Spawned from Document Graph · sub-task "Worktree spawner for per-task forks"', time: "5m ago" },
    ],
    logs: [
      { time: "21:08:17", text: "reading ticket CNV-104 requirements and ADR-07/ADR-12..." },
      { time: "21:08:19", text: "forking worktree at cnv-104-spawner from branch cnv-104" },
      { time: "21:08:20", text: "worktree fork complete, logging path before context wiring" },
      { time: "21:08:24", text: "writing worktree_spawner.go — fork + log-before-fork ordering" },
      { time: "21:08:51", text: "writing worktree_spawner_test.go" },
      { time: "21:09:03", text: "running go test ./application/orchestration/..." },
      { time: "21:09:07", text: "PASS: 4 tests, 0 failures" },
      { time: "21:09:08", text: "opening PR #142 — task/cnv-104-spawner into cnv-104" },
    ],
    contextItems: [
      { kind: "Requirement", text: "FR9 — spawn must fork a worktree per task from the ticket branch" },
      { kind: "Decision", text: "ADR-07 — worktrees are forked, never shared, across tasks" },
      { kind: "Sub-task", text: "Worktree spawner for per-task forks (from Document Graph, CNV-104)" },
      { kind: "RAG retrieval", text: "3 similar past spawners retrieved from pgvector for pattern reference" },
    ],
    decisions: [
      {
        title: "Which test runner to invoke",
        time: "21:09:03",
        chose: "go test ./application/orchestration/... (scoped to the touched package)",
        over: "running the full repo test suite",
        why: "ticket CNV-104's own gate only requires the touched package to pass before PR open.",
      },
      {
        title: "Worktree fork point",
        time: "21:08:19",
        chose: "forked from the ticket branch cnv-104, not develop",
        over: "forking from develop directly",
        why: "ADR-07 requires every task worktree to fork from its ticket branch.",
      },
    ],
  },
} satisfies Meta<typeof RunDetailScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Autonomous: Story = {};
export const HumanInTheLoop: Story = { args: { hitlWasOn: true, decisions: [] } };
