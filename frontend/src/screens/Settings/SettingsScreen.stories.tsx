import type { Meta, StoryObj } from "@storybook/react-vite";
import { SettingsScreen, type ClaudeAccount, type SettingsSection } from "./SettingsScreen";

const ACCOUNTS: ClaudeAccount[] = [
  { label: "console-key-1 (primary)", auth: "Console API key · sk-ant-…a91f", status: "idle — last ran CNV-104, 11m ago" },
  { label: "claude-1", auth: "OAuth · CLAUDE_CONFIG_DIR=~/.claude-profiles/claude-1", status: "idle — manual session only" },
  { label: "claude-2", auth: "OAuth · CLAUDE_CONFIG_DIR=~/.claude-profiles/claude-2", status: "idle — manual session only" },
];

const SECTIONS: SettingsSection[] = [
  {
    title: "Agents",
    fields: [
      { kind: "input", label: "Claude Code CLI path", hint: "binary used to spawn Claude agent runs", defaultValue: "/usr/local/bin/claude" },
      { kind: "input", label: "Codex CLI path", hint: "binary used to spawn Codex agent runs", defaultValue: "/usr/local/bin/codex" },
      { kind: "fixed", label: "Opposite-provider review", hint: "the merge gate's assignment rule, enforced in Orchestration and PR Reviews — Claude reviews Codex, Codex reviews Claude" },
    ],
  },
  {
    title: "Local RAG",
    fields: [
      { kind: "toggle", id: "ragEnabled", label: "Enable pgvector retrieval", hint: "lifecycle-wide context search across requirements, decisions, tests", defaultOn: true },
      { kind: "select", label: "Embedding model", hint: "used to index documents into pgvector", defaultValue: "text-embedding-3-large", options: ["text-embedding-3-large", "text-embedding-3-small"] },
      { kind: "toggle", id: "reindexOnMerge", label: "Reindex on ticket merge", hint: "rebuild embeddings once a ticket branch merges", defaultOn: true },
    ],
  },
  {
    title: "Rollout",
    fields: [
      { kind: "toggle", id: "serializedMerge", label: "Serialized merge only", hint: "block parallel merges into a ticket branch", defaultOn: true },
      { kind: "toggle", id: "e2eGate", label: "Ticket e2e gate before PR", hint: "require a passing e2e run before the ticket's PR to develop can open", defaultOn: true },
      { kind: "toggle", id: "gatedWriteback", label: "Gated Jira write-back", hint: "require manual confirm before writing status back to Jira", defaultOn: true },
    ],
  },
  {
    title: "Notifications",
    fields: [
      { kind: "toggle", id: "notifyFailure", label: "Desktop notification on run failure", hint: "surface a failed AgentRun immediately", defaultOn: true },
      { kind: "toggle", id: "notifyPrReady", label: "Desktop notification on PR ready", hint: "surface a council-approved PR", defaultOn: false },
    ],
  },
];

const meta = {
  title: "Screens/SettingsScreen",
  component: SettingsScreen,
  tags: ["autodocs"],
  args: { claudeAccounts: ACCOUNTS, sections: SECTIONS },
} satisfies Meta<typeof SettingsScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
