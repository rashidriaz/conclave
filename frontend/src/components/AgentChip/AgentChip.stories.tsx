import type { Meta, StoryObj } from "@storybook/react-vite";
import { AgentChip } from "./AgentChip";

const meta = {
  title: "Components/AgentChip",
  component: AgentChip,
  tags: ["autodocs"],
  args: { name: "Claude" },
  argTypes: {
    status: { control: "select", options: ["idle", "working", "blocked", "done"] },
  },
} satisfies Meta<typeof AgentChip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Idle: Story = { args: { name: "Claude", status: "idle" } };
export const Working: Story = { args: { name: "Codex", status: "working" } };
export const Blocked: Story = { args: { name: "Claude", status: "blocked" } };
export const Done: Story = { args: { name: "Codex", status: "done" } };

export const AllStatuses: Story = {
  render: () => (
    <div style={{ display: "flex", flexDirection: "column", gap: 8, alignItems: "flex-start" }}>
      <AgentChip name="Claude" status="idle" />
      <AgentChip name="Codex" status="working" />
      <AgentChip name="Claude" status="blocked" />
      <AgentChip name="Codex" status="done" />
    </div>
  ),
};
