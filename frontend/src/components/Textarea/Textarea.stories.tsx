import type { Meta, StoryObj } from "@storybook/react-vite";
import { Textarea } from "./Textarea";

const meta = {
  title: "Components/Textarea",
  component: Textarea,
  tags: ["autodocs"],
} satisfies Meta<typeof Textarea>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Description", placeholder: "Steps to reproduce..." },
};

export const WithHelperText: Story = {
  args: {
    label: "Description",
    placeholder: "Steps to reproduce...",
    helperText: "Markdown supported.",
  },
};

export const WithError: Story = {
  args: {
    label: "Description",
    helperText: "Markdown supported.",
    error: "Description is required",
  },
};

export const Disabled: Story = {
  args: { label: "Description", value: "Steps to reproduce...", disabled: true },
};
