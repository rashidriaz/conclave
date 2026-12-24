import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { RadioGroup } from "./RadioGroup";

const OPTIONS = [
  { value: "low", label: "Low" },
  { value: "medium", label: "Medium" },
  { value: "high", label: "High" },
];

const meta = {
  title: "Components/RadioGroup",
  component: RadioGroup,
  tags: ["autodocs"],
  args: { options: OPTIONS, onChange: fn() },
} satisfies Meta<typeof RadioGroup>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Priority" },
};

export const WithDefaultValue: Story = {
  args: { label: "Priority", defaultValue: "medium" },
};

export const WithHelperText: Story = {
  args: { label: "Priority", helperText: "How urgent is this ticket?" },
};

export const WithError: Story = {
  args: { label: "Priority", error: "Priority is required" },
};

export const Disabled: Story = {
  args: { label: "Priority", defaultValue: "medium", disabled: true },
};
