import type { Meta, StoryObj } from "@storybook/react-vite";
import { PlanningScreen } from "./PlanningScreen";

const meta = {
  title: "Screens/PlanningScreen",
  component: PlanningScreen,
  tags: ["autodocs"],
  args: {
    ticketKey: "CNV-122",
    title: "Secrets screen: OS keychain paste-to-store",
    statusLabel: "draft — not yet broken into sub-tasks",
    jiraSummary:
      "As an operator, I want to paste a secret value once and have it stored directly in the OS keychain, so Conclave never writes credentials to disk.",
    acceptanceCriteria: [
      "Add-secret form never round-trips the value through the Conclave process to disk",
      "Rotate preserves scope and consumers",
      "Revoke fails agent runs that still reference it, with a clear error",
    ],
    jiraUrl: "https://jira.example.com/CNV-122",
    subTasks: [
      "Add-secret form — paste-to-keychain, never touches disk",
      "Rotate-in-place — same keychain entry, new value",
      "Revoke confirm + dependent-run failure messaging",
    ],
  },
} satisfies Meta<typeof PlanningScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
