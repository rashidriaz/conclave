import type { Meta, StoryObj } from "@storybook/react-vite";
import { Input } from "./Input";

const meta = {
  title: "Components/Input",
  component: Input,
  tags: ["autodocs"],
  argTypes: {
    type: { control: "text" },
  },
} satisfies Meta<typeof Input>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Title", placeholder: "e.g. Fix the login redirect" },
};

export const Required: Story = {
  args: { label: "Title", placeholder: "e.g. Fix the login redirect", required: true },
};

export const WithHelperText: Story = {
  args: {
    label: "Title",
    placeholder: "e.g. Fix the login redirect",
    helperText: "Keep it under 80 characters.",
  },
};

export const WithError: Story = {
  args: {
    label: "Title",
    value: "",
    helperText: "Keep it under 80 characters.",
    error: "Title is required",
  },
};

export const Disabled: Story = {
  args: { label: "Title", value: "Fix the login redirect", disabled: true },
};
