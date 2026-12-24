import type { Meta, StoryObj } from "@storybook/react-vite";
import { SecretsScreen, type Secret } from "./SecretsScreen";

const SECRETS: Secret[] = [
  { name: "ANTHROPIC_API_KEY", scope: "global", suffix: "a91f", rotated: "14d ago" },
  { name: "OPENAI_API_KEY (Codex)", scope: "global", suffix: "7c02", rotated: "14d ago" },
  { name: "JIRA_SERVICE_TOKEN", scope: "global", suffix: "b31e", rotated: "61d ago" },
  { name: "CNV-104_DEPLOY_KEY", scope: "per-ticket", suffix: "f04a", rotated: "2d ago" },
  { name: "PGVECTOR_DB_PASSWORD", scope: "global", suffix: "9e2c", rotated: "90d ago" },
];

const meta = {
  title: "Screens/SecretsScreen",
  component: SecretsScreen,
  tags: ["autodocs"],
  args: {
    secrets: SECRETS,
    ticketOptions: [
      { value: "CNV-104", label: "CNV-104 — CLI spawner: worktree create + billion-context wiring" },
      { value: "CNV-108", label: "CNV-108 — Local RAG retrieval for incoming PR review" },
      { value: "CNV-111", label: "CNV-111 — Reviewer council: Claude↔Codex assignment" },
    ],
  },
} satisfies Meta<typeof SecretsScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
