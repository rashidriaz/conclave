import type { Meta, StoryObj } from "@storybook/react-vite";
import { OrchestrationScreen, type AgentRun, type TicketGraph } from "./OrchestrationScreen";

const RUNS: AgentRun[] = [
  { id: "run-4471", ticket: "CNV-104", task: "Worktree spawner for per-task forks", agentName: "Claude", status: "done", duration: "04:51", primaryAction: "View", hasDetail: true },
  { id: "run-4470", ticket: "CNV-104", task: "Billion-context wiring", agentName: "Codex", status: "needs review", duration: "11:03", primaryAction: "Review", hasDetail: false },
  { id: "run-4468", ticket: "CNV-108", task: "Local RAG retrieval — index build", agentName: "Claude", status: "queued", duration: "—", primaryAction: "Cancel", hasDetail: false },
  { id: "run-4465", ticket: "CNV-111", task: "Council: opposite-provider assignment", agentName: "Codex", status: "failed", duration: "02:47", primaryAction: "Retry", hasDetail: false },
  { id: "run-4461", ticket: "CNV-096", task: "MCP server: update tool contract", agentName: "Claude", status: "done", duration: "06:31", primaryAction: "View", hasDetail: false },
  { id: "run-4459", ticket: "CNV-091", task: "Ticket e2e gate", agentName: "Codex", status: "done", duration: "03:58", primaryAction: "View", hasDetail: false },
  { id: "run-4455", ticket: "CNV-081", task: "Docker-compose pgvector scaffold", agentName: "Claude", status: "done", duration: "09:14", primaryAction: "View", hasDetail: false },
];

const GRAPHS: TicketGraph[] = [
  {
    ticket: "CNV-104",
    branch: "cnv-104",
    tasks: [
      { label: "Worktree spawner", agentName: "Claude", reviewAgentName: "Codex", reviewStatus: "in review", hasPr: true, hasLink: true },
      { label: "Billion-context wiring", agentName: "Codex", reviewAgentName: "Claude", reviewStatus: "needs review", hasPr: false, hasLink: false },
      { label: "Serialized merge", agentName: "Claude", reviewAgentName: "Codex", reviewStatus: "in review", hasPr: false, hasLink: false },
    ],
  },
];

const meta = {
  title: "Screens/OrchestrationScreen",
  component: OrchestrationScreen,
  tags: ["autodocs"],
  args: {
    runs: RUNS,
    ticketGraphs: GRAPHS,
    tasksByTicket: {
      "CNV-104": ["Worktree spawner for per-task forks", "Billion-context wiring into spawn payload", "Serialized merge back to ticket branch", "Ticket e2e smoke run"],
      "CNV-108": ["Ticket e2e smoke run"],
      "CNV-111": ["Ticket e2e smoke run"],
    },
    playbookOptions: [
      { name: "dependency-bump-changelog", specialist: "dependency-updater" },
      { name: "db-migration-rollback-check", specialist: "db-migration-specialist" },
      { name: "security-scan-touched-files", specialist: "security-reviewer" },
    ],
  },
} satisfies Meta<typeof OrchestrationScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
