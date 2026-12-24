import type { Meta, StoryObj } from "@storybook/react-vite";
import { Badge } from "./Badge";

const meta = {
  title: "Components/Badge",
  component: Badge,
  tags: ["autodocs"],
  argTypes: {
    variant: { control: "select", options: ["neutral", "info", "success", "warning", "danger"] },
  },
} satisfies Meta<typeof Badge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Neutral: Story = { args: { variant: "neutral", children: "Backlog" } };
export const Info: Story = { args: { variant: "info", children: "In Progress" } };
export const Warning: Story = { args: { variant: "warning", children: "In Review" } };
export const Success: Story = { args: { variant: "success", children: "Done" } };
export const Danger: Story = { args: { variant: "danger", children: "Blocked" } };

export const TicketStatuses: Story = {
  render: () => (
    <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
      <Badge variant="neutral">Backlog</Badge>
      <Badge variant="info">In Progress</Badge>
      <Badge variant="warning">In Review</Badge>
      <Badge variant="danger">Blocked</Badge>
      <Badge variant="success">Done</Badge>
    </div>
  ),
};
