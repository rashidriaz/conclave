import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Select } from "./Select";

const OPTIONS = [
  { value: "db", label: "Database" },
  { value: "api", label: "API" },
  { value: "frontend", label: "Frontend" },
];

const meta = {
  title: "Components/Select",
  component: Select,
  tags: ["autodocs"],
  args: { options: OPTIONS, onChange: fn() },
} satisfies Meta<typeof Select>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { label: "Area", placeholder: "Choose an area" },
};

export const WithHelperText: Story = {
  args: { label: "Area", placeholder: "Choose an area", helperText: "Pick the closest area." },
};

export const WithError: Story = {
  args: { label: "Area", placeholder: "Choose an area", error: "Area is required" },
};

export const Disabled: Story = {
  args: { label: "Area", defaultValue: "api", disabled: true },
};
