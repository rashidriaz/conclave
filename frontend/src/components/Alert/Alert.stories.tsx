import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Alert } from "./Alert";

const meta = {
  title: "Components/Alert",
  component: Alert,
  tags: ["autodocs"],
  argTypes: {
    variant: { control: "select", options: ["info", "success", "warning", "danger"] },
  },
} satisfies Meta<typeof Alert>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Info: Story = {
  args: { variant: "info", title: "Heads up", children: "A new PR is ready for your review." },
};

export const Success: Story = {
  args: { variant: "success", title: "Saved", children: "Your changes have been saved." },
};

export const Warning: Story = {
  args: {
    variant: "warning",
    title: "Branch protection not applied",
    children: "GitHub Pro or a public repo is required to apply these rulesets.",
  },
};

export const Danger: Story = {
  args: { variant: "danger", title: "Build failed", children: "Check the CI logs for details." },
};

export const Dismissible: Story = {
  args: {
    variant: "info",
    title: "Heads up",
    children: "A new PR is ready for your review.",
    onDismiss: fn(),
  },
};

export const WithoutTitle: Story = {
  args: { variant: "info", children: "Just a plain message, no title." },
};
