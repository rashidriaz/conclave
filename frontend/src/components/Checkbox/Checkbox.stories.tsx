import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Checkbox } from "./Checkbox";

const meta = {
  title: "Components/Checkbox",
  component: Checkbox,
  tags: ["autodocs"],
  args: { onChange: fn() },
} satisfies Meta<typeof Checkbox>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Notify me about ticket updates" },
};

export const Checked: Story = {
  args: { label: "Notify me about ticket updates", defaultChecked: true },
};

export const WithHelperText: Story = {
  args: {
    label: "Notify me about ticket updates",
    helperText: "Sends an email whenever this ticket changes status.",
  },
};

export const WithError: Story = {
  args: {
    label: "I accept the terms",
    error: "You must accept the terms to continue",
  },
};

export const Disabled: Story = {
  args: { label: "Notify me about ticket updates", disabled: true },
};
