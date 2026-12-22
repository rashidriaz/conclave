import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Search } from "./Search";

const meta = {
  title: "Components/Search",
  component: Search,
  tags: ["autodocs"],
  args: { onChange: () => undefined },
} satisfies Meta<typeof Search>;

export default meta;
type Story = StoryObj<typeof meta>;

function ControlledSearch(props: React.ComponentProps<typeof Search>) {
  const [value, setValue] = useState(props.value);
  return <Search {...props} value={value} onChange={setValue} />;
}

export const Default: Story = {
  render: (args) => <ControlledSearch {...args} />,
  args: { value: "" },
};

export const WithValue: Story = {
  render: (args) => <ControlledSearch {...args} />,
  args: { value: "login bug" },
};

export const CustomLabel: Story = {
  render: (args) => <ControlledSearch {...args} />,
  args: { value: "", label: "Search tickets", placeholder: "Search tickets..." },
};

export const Disabled: Story = {
  render: (args) => <ControlledSearch {...args} />,
  args: { value: "login bug", disabled: true },
};
