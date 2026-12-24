import type { Meta, StoryObj } from "@storybook/react-vite";
import { RolesScreen, type Role } from "./RolesScreen";

const ROLES: Role[] = [
  {
    name: "Implementer + Reviewer",
    scope: "primary ticket work",
    permissions: [
      { label: "Spawn an AgentRun", mark: "allowed" },
      { label: "Open task worktrees", mark: "allowed" },
      { label: "Write to task branch", mark: "allowed" },
      { label: "Claim a ReviewCycle", mark: "allowed" },
      { label: "Review the other provider's PRs", mark: "allowed" },
      { label: "Review own PRs", mark: "denied" },
      { label: "Merge to ticket branch", mark: "allowed" },
      { label: "Write-back to Jira", mark: "gated" },
      { label: "Read/write secrets", mark: "denied" },
      { label: "Edit roles or settings", mark: "denied" },
    ],
  },
];

const meta = {
  title: "Screens/RolesScreen",
  component: RolesScreen,
  tags: ["autodocs"],
  args: { roles: ROLES },
} satisfies Meta<typeof RolesScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
