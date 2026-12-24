import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { FilterPills } from "./FilterPills";

const OPTIONS = [
  { value: "bug", label: "Bug" },
  { value: "feature", label: "Feature" },
  { value: "chore", label: "Chore" },
  { value: "docs", label: "Docs" },
];

const meta = {
  title: "Components/FilterPills",
  component: FilterPills,
  tags: ["autodocs"],
  args: { onChange: () => undefined },
} satisfies Meta<typeof FilterPills>;

export default meta;
type Story = StoryObj<typeof meta>;

function ControlledPills(props: React.ComponentProps<typeof FilterPills>) {
  const [selected, setSelected] = useState(props.selected);
  return <FilterPills {...props} selected={selected} onChange={setSelected} />;
}

export const Default: Story = {
  render: (args) => <ControlledPills {...args} />,
  args: { options: OPTIONS, selected: [] },
};

export const WithSelection: Story = {
  render: (args) => <ControlledPills {...args} />,
  args: { options: OPTIONS, selected: ["bug", "chore"] },
};
