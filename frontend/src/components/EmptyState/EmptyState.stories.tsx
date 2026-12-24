import type { Meta, StoryObj } from "@storybook/react-vite";
import { EmptyState } from "./EmptyState";
import { Button } from "../Button/Button";

const meta = {
  title: "Components/EmptyState",
  component: EmptyState,
  tags: ["autodocs"],
} satisfies Meta<typeof EmptyState>;

export default meta;
type Story = StoryObj<typeof meta>;

export const TitleOnly: Story = {
  args: { title: "No tickets yet" },
};

export const WithDescription: Story = {
  args: {
    title: "No tickets yet",
    description: "Create your first ticket to start tracking work on this project.",
  },
};

export const WithAction: Story = {
  args: {
    title: "No tickets yet",
    description: "Create your first ticket to start tracking work on this project.",
    action: <Button variant="primary">Create ticket</Button>,
  },
};
