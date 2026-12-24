import type { Meta, StoryObj } from "@storybook/react-vite";
import { SubTaskDetailScreen } from "./SubTaskDetailScreen";

const meta = {
  title: "Screens/SubTaskDetailScreen",
  component: SubTaskDetailScreen,
  tags: ["autodocs"],
  args: {
    subTaskKey: "CNV-104-1",
    ticketKey: "CNV-104",
    initialTitle: "Worktree spawner for per-task forks",
    initialDescription:
      "Fork an isolated git worktree per sub-task from the ticket branch cnv-104, wire the billion-context payload in by reference, and log the fork path before wiring starts so a crash mid-wiring leaves a recoverable, not orphaned, worktree.",
    satisfies: "FR9 — spawn must fork a worktree per task from the ticket branch",
    initialStatus: "in-review",
    meta: [
      { label: "Worktree", value: "cnv-104-spawner" },
      { label: "Branch", value: "task/cnv-104-spawner" },
      { label: "Linked PR", value: "#142" },
      { label: "Created", value: "3h ago" },
    ],
    activity: [
      { text: "Status changed to In review", time: "12m ago" },
      { text: "Claude opened PR #142 for task/cnv-104-spawner", time: "1h ago" },
      { text: "Status changed to In progress", time: "2h ago" },
      { text: "Sub-task created from Planning — approved alongside 2 siblings", time: "3h ago" },
    ],
  },
} satisfies Meta<typeof SubTaskDetailScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
