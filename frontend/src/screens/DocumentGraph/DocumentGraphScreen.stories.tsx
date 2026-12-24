import type { Meta, StoryObj } from "@storybook/react-vite";
import { DocumentGraphScreen, type SubTask } from "./DocumentGraphScreen";

const TASKS: SubTask[] = [
  {
    name: "Worktree spawner for per-task forks",
    worktree: "cnv-104-spawner",
    agentName: "Claude",
    branch: "task/cnv-104-spawner",
    reviewStatus: "in review",
    tests: [{ text: "worktree_spawner_test.go — fork creates isolated worktree", passed: true }],
    logs: [
      { time: "21:08:17", text: "reading ticket CNV-104 requirements and ADR-07/ADR-12..." },
      { time: "21:08:20", text: "worktree fork complete, logging path before context wiring" },
      { time: "21:08:51", text: "writing worktree_spawner_test.go" },
    ],
  },
  {
    name: "Billion-context wiring into spawn payload",
    worktree: "cnv-104-context",
    agentName: "Codex",
    branch: "task/cnv-104-context",
    reviewStatus: "needs review",
    tests: [{ text: "context_wire_test.go — reference passed, no copy", passed: true }],
    logs: [
      { time: "21:41:02", text: "consulting Codex on reference-passing across worktree boundary" },
      { time: "21:41:19", text: "confirmed — wiring context by path reference" },
    ],
  },
  {
    name: "Serialized merge back to ticket branch",
    worktree: "cnv-104-merge",
    agentName: "Claude",
    branch: "task/cnv-104-merge",
    reviewStatus: "in review",
    tests: [{ text: "merge_serial_test.go — second concurrent merge is rejected", passed: false }],
    logs: [
      { time: "22:02:10", text: "opening cross-review on task/cnv-104-merge" },
      { time: "22:02:44", text: "awaiting Codex fencing-token review" },
    ],
  },
  {
    name: "Ticket e2e smoke run",
    worktree: "cnv-104-e2e",
    agentName: "Codex",
    branch: "task/cnv-104-e2e",
    reviewStatus: "queued",
    tests: [{ text: "no unit tests — this sub-task IS the e2e run", passed: false }],
    logs: [{ time: "—", text: "queued — waiting on 3 sibling sub-tasks to merge" }],
  },
];

const meta = {
  title: "Screens/DocumentGraphScreen",
  component: DocumentGraphScreen,
  tags: ["autodocs"],
  args: {
    ticketKey: "CNV-104",
    title: "CLI spawner: worktree create + billion-context wiring",
    statusLabel: "in progress",
    mainAgentName: "Claude Code",
    jiraUrl: "https://jira.example.com/CNV-104",
    tasks: TASKS,
    ticketTests: [
      { text: "e2e/spawn_smoke.spec — full round trip against the ticket branch", passed: false },
      { text: "ticket_gate_test.go — ticket e2e gate before PR open", passed: false },
    ],
    requirements: [
      "FR9 — spawn must fork a worktree per task from the ticket branch",
      "FR11 — agent runs carry full billion-context window",
      "NFR3 — spawn latency under 2s on local hardware",
    ],
    decisions: [
      "ADR-07 — worktrees are forked, never shared, across tasks",
      "ADR-12 — context window is passed by reference, not copied",
    ],
    documentTests: [
      { text: "worktree_spawner_test.go — fork creates isolated worktree", passed: true },
      { text: "context_wire_test.go — reference passed, no copy", passed: true },
      { text: "merge_serial_test.go — second concurrent merge is rejected", passed: false },
      { text: "e2e/spawn_smoke.spec — full round trip", passed: false },
    ],
    taskLinks: [
      "Worktree spawner for per-task forks → satisfies FR9",
      "Billion-context wiring → satisfies FR11, ADR-12",
      "Serialized merge → checked by merge_serial_test.go (pending)",
      "Ticket e2e smoke run → verifies NFR3",
    ],
    activity: [
      { text: "Codex opened cross-review on task/cnv-104-merge", time: "12m ago" },
      { text: "Codex pushed task/cnv-104-context for review — Claude assigned as cross-reviewer", time: "38m ago" },
      { text: "Claude opened PR #142 for task/cnv-104-spawner, Codex reviewing", time: "1h ago" },
      { text: "Ticket branch cnv-104 created from develop", time: "3h ago" },
    ],
  },
} satisfies Meta<typeof DocumentGraphScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
