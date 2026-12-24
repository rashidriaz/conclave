import type { Meta, StoryObj } from "@storybook/react-vite";
import { PRReviewsScreen, type PullRequest } from "./PRReviewsScreen";

const PRS: PullRequest[] = [
  { repo: "conclave", number: 142, title: "feat: worktree spawner for per-task forks (CNV-104)", author: "claude-agent", opened: "12m ago", state: "reviewing", reviewerName: "Codex", claimed: "9m ago", hasDetail: true, githubUrl: "https://github.com/example/conclave/pull/142", ticket: "CNV-104" },
  { repo: "conclave", number: 141, title: "feat: local RAG retrieval for incoming PR review (CNV-108)", author: "claude-agent", opened: "41m ago", state: "changes requested", reviewerName: "Codex", claimed: "28m ago", hasDetail: false, githubUrl: "https://github.com/example/conclave/pull/141", ticket: "CNV-108" },
  { repo: "conclave", number: 139, title: "fix: dedup-safe ReviewCycle claiming (CNV-111)", author: "codex-agent", opened: "2h ago", state: "approved", reviewerName: "Claude", claimed: "1h ago", hasDetail: false, githubUrl: "https://github.com/example/conclave/pull/139", ticket: "CNV-111" },
  { repo: "conclave-platform", number: 58, title: "chore: MCP context server tool contracts (CNV-096)", author: "claude-agent", opened: "3h ago", state: "conflict", reviewerName: "Codex", claimed: "2h ago", hasDetail: false, githubUrl: "https://github.com/example/conclave-platform/pull/58", ticket: "CNV-096" },
  { repo: "conclave", number: 136, title: "test: ticket e2e gate before PR open (CNV-091)", author: "codex-agent", opened: "1d ago", state: "approved", reviewerName: "Claude", claimed: "23h ago", hasDetail: false, githubUrl: "https://github.com/example/conclave/pull/136", ticket: "CNV-091" },
  { repo: "conclave", number: 129, title: "chore: monorepo layout + docker-compose pgvector (CNV-081)", author: "claude-agent", opened: "3d ago", state: "approved", reviewerName: "Codex", claimed: "3d ago", hasDetail: false, githubUrl: "https://github.com/example/conclave/pull/129", ticket: "CNV-081" },
];

const meta = {
  title: "Screens/PRReviewsScreen",
  component: PRReviewsScreen,
  tags: ["autodocs"],
  args: { prs: PRS },
} satisfies Meta<typeof PRReviewsScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
